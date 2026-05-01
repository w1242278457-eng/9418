package runner

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/codong-lang/codong/engine/goirgen"
	"github.com/codong-lang/codong/engine/lexer"
	"github.com/codong-lang/codong/engine/parser"
	"github.com/codong-lang/codong/stdlib/codongerror"
)

// goModTemplate is the minimal go.mod template for all Codong programs.
// go mod tidy will automatically add/remove dependencies based on actual imports.
const goModTemplate = `module codong-app

go 1.22
`

// cacheDir returns ~/.codong/cache
func cacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	return filepath.Join(home, ".codong", "cache")
}

// cachedBinary returns the path to the cached binary for a given Go source hash.
// Returns ("", false) if not cached.
func cachedBinary(goSource string) (string, bool) {
	h := sha256.Sum256([]byte(goSource))
	key := fmt.Sprintf("%x", h)
	bin := filepath.Join(cacheDir(), key, "main")
	if info, err := os.Stat(bin); err == nil && !info.IsDir() {
		return bin, true
	}
	return filepath.Join(cacheDir(), key, "main"), false
}

// Run compiles and runs a .cod file via Go IR.
// If the file has been compiled before (same content), the cached binary is reused.
func Run(codFile string) error {
	return RunWithArgs(codFile, []string{})
}

// RunWithArgs compiles and runs a .cod file with command-line arguments.
func RunWithArgs(codFile string, args []string) error {
	source, err := os.ReadFile(codFile)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", codFile, err)
	}

	sourceDir := filepath.Dir(codFile)
	if absDir, err := filepath.Abs(sourceDir); err == nil {
		sourceDir = absDir
	}

	goSource, parseErrors := compile(string(source), sourceDir)
	if len(parseErrors) > 0 {
		for _, e := range parseErrors {
			formatted := formatParseError(e, string(source))
			fmt.Println(formatted)
		}
		os.Exit(1)
	}

	// Check compilation cache
	binPath, cached := cachedBinary(goSource)
	if cached {
		return execBinaryWithArgs(binPath, args)
	}

	// Cache miss: compile to persistent binary
	if err := os.MkdirAll(filepath.Dir(binPath), 0755); err != nil {
		// Fall back to go run if cache dir can't be created
		return runGoSourceWithArgs(goSource, args)
	}
	if err := buildGoSourceTo(goSource, binPath); err != nil {
		return err
	}
	return execBinaryWithArgs(binPath, args)
}

// execBinaryWithArgs runs a pre-compiled binary with arguments.
func execBinaryWithArgs(binPath string, args []string) error {
	allArgs := append([]string{binPath}, args...)
	return syscall.Exec(binPath, allArgs, os.Environ())
}

// Build compiles a .cod file to a standalone binary.
func Build(codFile, outputPath string, static bool) error {
	source, err := os.ReadFile(codFile)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", codFile, err)
	}

	sourceDir := filepath.Dir(codFile)
	if absDir, err := filepath.Abs(sourceDir); err == nil {
		sourceDir = absDir
	}

	goSource, parseErrors := compile(string(source), sourceDir)
	if len(parseErrors) > 0 {
		for _, e := range parseErrors {
			formatted := formatParseError(e, string(source))
			fmt.Fprintln(os.Stderr, formatted)
		}
		os.Exit(1)
	}

	return buildGoSource(goSource, outputPath, static)
}

func compile(source string, sourceDir string) (string, []string) {
	l := lexer.New(source)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		var errs []string
		for _, e := range p.Errors() {
			errs = append(errs, e)
		}
		return "", errs
	}
	goSource := goirgen.Generate(program, sourceDir)
	return goSource, nil
}

func runGoSource(goSource string) error {
	return runGoSourceWithArgs(goSource, []string{})
}

func runGoSourceWithArgs(goSource string, args []string) error {
	dir, err := os.MkdirTemp("", "codong-run-*")
	if err != nil {
		return fmt.Errorf("cannot create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	return execInDirWithArgs(dir, goSource, "run", args)
}

// buildGoSourceTo compiles Go source to a specific output binary path (used by cache).
func buildGoSourceTo(goSource, outputPath string) error {
	dir, err := os.MkdirTemp("", "codong-build-*")
	if err != nil {
		return fmt.Errorf("cannot create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	return execInDirWithStatic(dir, goSource, outputPath, false)
}

func buildGoSource(goSource, outputPath string, static bool) error {
	dir, err := os.MkdirTemp("", "codong-build-*")
	if err != nil {
		return fmt.Errorf("cannot create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("invalid output path: %w", err)
	}

	return execInDirWithStatic(dir, goSource, absOutput, static)
}

func execInDirWithStatic(dir, goSource, outputPath string, static bool) error {
	// Write main.go
	mainFile := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainFile, []byte(goSource), 0644); err != nil {
		return fmt.Errorf("cannot write main.go: %w", err)
	}

	// Write fixed go.mod - go mod tidy will remove unused dependencies
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goModTemplate), 0644); err != nil {
		return fmt.Errorf("cannot write go.mod: %w", err)
	}

	// Run go mod tidy (suppress output — module download messages pollute test output)
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	tidy.Stdout = nil
	tidy.Stderr = nil
	if err := tidy.Run(); err != nil {
		return fmt.Errorf("go mod tidy failed: %w", err)
	}

	// go build -o output main.go
	// Use -ldflags for static linking on supported platforms
	var cmd *exec.Cmd
	if static {
		// Static compilation: use -ldflags to link statically
		// -s -w: strip debug info
		// -extldflags "-static": tell external linker to link statically
		// CGO_ENABLED=0: disable CGO for pure Go static binary
		cmd = exec.Command("go", "build", "-ldflags", "-s -w -extldflags '-static'", "-o", outputPath, "main.go")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	} else {
		// Normal build: strip debug info and disable CGO to reduce binary size
		cmd = exec.Command("go", "build", "-ldflags", "-s -w", "-o", outputPath, "main.go")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	}
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	var buildStderr bytes.Buffer
	cmd.Stderr = &buildStderr
	if err := cmd.Run(); err != nil {
		// Translate Go build errors to Codong errors
		stderr := buildStderr.String()
		if strings.Contains(stderr, "# command-line-arguments") || strings.Contains(stderr, "main.go:") {
			codongErr := translateGoError(stderr)
			fmt.Print(codongErr)
			os.Exit(1)
		}
		return fmt.Errorf("go build failed: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Built: %s\n", outputPath)
	return nil
}

func execInDirWithArgs(dir, goSource, mode string, args []string, extra ...string) error {
	// Write main.go
	mainFile := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainFile, []byte(goSource), 0644); err != nil {
		return fmt.Errorf("cannot write main.go: %w", err)
	}

	// Write fixed go.mod - go mod tidy will remove unused dependencies
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goModTemplate), 0644); err != nil {
		return fmt.Errorf("cannot write go.mod: %w", err)
	}

	// Run go mod tidy (suppress output — module download messages pollute test output)
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	tidy.Stdout = nil
	tidy.Stderr = nil
	if err := tidy.Run(); err != nil {
		return fmt.Errorf("go mod tidy failed: %w", err)
	}

	if mode == "run" {
		// go run main.go [args...] — intercept stderr to convert Go errors to Codong errors
		goArgs := append([]string{"run", "main.go"}, args...)
		cmd := exec.Command("go", goArgs...)
		cmd.Dir = dir
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		var stderrBuf bytes.Buffer
		cmd.Stderr = &stderrBuf
		err := cmd.Run()
		if err != nil {
			stderr := stderrBuf.String()
			// Check if it's a Go compilation error (not a runtime error)
			if strings.Contains(stderr, "# command-line-arguments") {
				// Convert Go compile errors to Codong error format
				codongErr := translateGoError(stderr)
				fmt.Print(codongErr) // to stdout for test compatibility
				os.Exit(1)
			}
			// Check for runtime panics and convert to Codong errors
			if strings.Contains(stderr, "goroutine") && strings.Contains(stderr, "panic") {
				codongErr := translateRuntimePanic(stderr)
				if codongErr != "" {
					fmt.Print(codongErr)
					os.Exit(1)
				}
			}
			// If stderr is empty or only contains "exit status N" from go run,
			// the program already handled the error output
			// (e.g., via cPanicExit which prints to stdout and calls os.Exit)
			trimmed := strings.TrimSpace(stderr)
			if trimmed == "" || strings.HasPrefix(trimmed, "exit status") {
				os.Exit(1)
			}
			// Runtime error — pass through
			fmt.Fprint(os.Stderr, stderrBuf.String())
			os.Exit(1)
		}
		// Success — pass through any stderr (like server listening messages)
		// but filter out Go module download noise
		if stderrBuf.Len() > 0 {
			for _, line := range strings.Split(stderrBuf.String(), "\n") {
				if strings.HasPrefix(line, "go: finding") || strings.HasPrefix(line, "go: found") || strings.HasPrefix(line, "go: downloading") {
					continue
				}
				if strings.TrimSpace(line) != "" {
					fmt.Fprintln(os.Stderr, line)
				}
			}
		}
		return nil
	}

	// go build -o output main.go
	outputPath := extra[0]
	cmd := exec.Command("go", "build", "-o", outputPath, "main.go")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	var buildStderr bytes.Buffer
	cmd.Stderr = &buildStderr
	if err := cmd.Run(); err != nil {
		// Translate Go build errors to Codong errors
		stderr := buildStderr.String()
		if strings.Contains(stderr, "# command-line-arguments") || strings.Contains(stderr, "main.go:") {
			codongErr := translateGoError(stderr)
			fmt.Print(codongErr)
			os.Exit(1)
		}
		return fmt.Errorf("go build failed: %w", err)
	}
	if mode == "build" {
		fmt.Fprintf(os.Stderr, "Built: %s\n", outputPath)
	}
	return nil
}

// translateRuntimePanic converts Go runtime panics to Codong error format.
func translateRuntimePanic(stderr string) string {
	type codongError struct {
		Code    string `json:"code"`
		Error   string `json:"error"`
		Message string `json:"message"`
		Fix     string `json:"fix"`
		Retry   bool   `json:"retry"`
	}

	var ce codongError
	ce.Error = "runtime"
	ce.Retry = false

	switch {
	case strings.Contains(stderr, "interface conversion") && strings.Contains(stderr, "func("):
		ce.Code = "E1004_UNDEFINED_FUNC"
		ce.Message = "attempted to call a non-function value"
		ce.Fix = "ensure the value is a function before calling it"
	case strings.Contains(stderr, "runtime: goroutine stack exceeds"):
		ce.Code = "E9002_STACK_OVERFLOW"
		ce.Message = "maximum call stack exceeded"
		ce.Fix = "check for infinite recursion or add a base case"
	case strings.Contains(stderr, "index out of range"):
		ce.Code = "E1005_INDEX_ERROR"
		ce.Message = "list index out of bounds"
		ce.Fix = "check the list length before accessing by index"
	default:
		return ""
	}

	s := fmt.Sprintf("[%s] %s\n", ce.Code, ce.Message)
	if ce.Fix != "" {
		s += fmt.Sprintf("  fix: %s\n", ce.Fix)
	}
	return s
}

// formatParseError parses and formats a parser error with context.
func formatParseError(errStr, source string) string {
	parseErr := &codongerror.ParseError{
		Line:    1,
		Column:  1,
		Message: errStr,
	}

	// Parse line number from error string
	lineRe := regexp.MustCompile(`line (\d+)`)
	if matches := lineRe.FindStringSubmatch(errStr); len(matches) > 1 {
		if lineNum, err := strconv.Atoi(matches[1]); err == nil {
			parseErr.Line = lineNum
		}
	}

	// Extract source line
	lines := strings.Split(source, "\n")
	if parseErr.Line >= 1 && parseErr.Line <= len(lines) {
		parseErr.SourceLine = lines[parseErr.Line-1]
	}

	// Parse expected/got
	expectedRe := regexp.MustCompile(`expected ([^,]+), got ([^)]+)`)
	if matches := expectedRe.FindStringSubmatch(errStr); len(matches) > 2 {
		parseErr.Expected = matches[1]
		parseErr.Got = matches[2]
	}

	// Clean up message - remove "line X: " prefix
	msg := errStr
	if idx := strings.Index(msg, ": "); idx != -1 {
		msg = strings.TrimSpace(msg[idx+1:])
	}
	parseErr.Message = msg

	return codongerror.FormatParseError(parseErr)
}

// translateGoError converts Go compiler errors to Codong error format.
func translateGoError(stderr string) string {
	for _, line := range strings.Split(stderr, "\n") {
		// Skip non-error lines
		if !strings.Contains(line, "main.go:") {
			continue
		}

		// Extract error message: "./main.go:123:45: error message here"
		// Parse line:col from Go error format
		lineColRe := regexp.MustCompile(`main\.go:(\d+):(\d+):\s*(.+)`)
		matches := lineColRe.FindStringSubmatch(line)
		if len(matches) < 4 {
			continue
		}

		lineNum, _ := strconv.Atoi(matches[1])
		colNum, _ := strconv.Atoi(matches[2])
		msg := strings.TrimSpace(matches[3])

		runtimeErr := &codongerror.RuntimeError{
			Line:   lineNum,
			Column: colNum,
		}

		switch {
		case strings.Contains(msg, "undefined:"):
			varName := strings.TrimSpace(strings.TrimPrefix(msg, "undefined:"))
			// Check for common user mistakes
			if varName == "_len" || varName == "len" {
				runtimeErr.Code = codongerror.E1004_UNDEFINED_FUNC
				runtimeErr.Message = "len() is not a Codong function. Use .len() method instead"
				runtimeErr.Fix = "use items.len() instead of len(items)"
			} else if varName == "console" {
				runtimeErr.Code = codongerror.E1004_UNDEFINED_FUNC
				runtimeErr.Message = "console.log() is not a Codong function"
				runtimeErr.Fix = "use print() instead: print(\"your message\")"
			} else if varName == "log" {
				runtimeErr.Code = codongerror.E1004_UNDEFINED_FUNC
				runtimeErr.Message = "log() is not a Codong function"
				runtimeErr.Fix = "use print() instead: print(\"your message\")"
			} else {
				runtimeErr.Code = codongerror.E1003_UNDEFINED_VAR
				runtimeErr.VarName = varName
				runtimeErr.Message = fmt.Sprintf("variable '%s' is not defined", varName)
				runtimeErr.Fix = fmt.Sprintf("declare %s before using it: %s = value", varName, varName)
			}

		case strings.Contains(msg, "declared and not used:"):
			varName := strings.TrimSpace(strings.TrimPrefix(msg, "declared and not used:"))
			runtimeErr.Code = codongerror.E1001_SYNTAX_ERROR
			runtimeErr.Message = fmt.Sprintf("variable '%s' is declared but never used", varName)
			runtimeErr.Fix = fmt.Sprintf("use or remove the variable '%s'", varName)

		case strings.Contains(msg, "cannot use _ as value"):
			runtimeErr.Code = codongerror.E1001_SYNTAX_ERROR
			runtimeErr.Message = "invalid use of _ identifier"
			runtimeErr.Fix = "use a named variable instead"

		case strings.Contains(msg, "use of untyped nil"):
			runtimeErr.Code = codongerror.E1001_SYNTAX_ERROR
			runtimeErr.Message = "invalid nil assignment"
			runtimeErr.Fix = "check the expression"

		case strings.Contains(msg, "len (built-in) must be called"):
			runtimeErr.Code = codongerror.E1004_UNDEFINED_FUNC
			runtimeErr.Message = "len() is not a Codong function. Use .len() method instead"
			runtimeErr.Fix = "use items.len() instead of len(items)"

		case strings.Contains(msg, "too many return values"):
			runtimeErr.Code = codongerror.E1001_SYNTAX_ERROR
			runtimeErr.Message = "nested try/catch error propagation"
			runtimeErr.Fix = "simplify error handling"

		default:
			// For unrecognized errors, show the original message
			runtimeErr.Code = codongerror.E1001_SYNTAX_ERROR
			runtimeErr.Message = msg
		}

		return codongerror.FormatRuntimeError(runtimeErr)
	}

	// If no pattern matched, return original with some context
	return stderr
}
