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
				fmt.Print(codongErr)
				os.Exit(1)
			}
			// If stderr is empty or only contains "exit status N" from go run,
			// the program already handled the error output
			// (e.g., via cPanicExit which prints to stdout and calls os.Exit)
			trimmed := strings.TrimSpace(stderr)
			if trimmed == "" || strings.HasPrefix(trimmed, "exit status") {
				os.Exit(1)
			}
			// Use fallback format for any remaining errors (never pass raw Go errors)
			fmt.Print(codongerror.FormatFallbackError(trimmed))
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
// Uses unified three-section format and never returns empty string.
func translateRuntimePanic(stderr string) string {
	var code, message, fix string

	switch {
	case strings.Contains(stderr, "interface conversion") && strings.Contains(stderr, "func("):
		code = codongerror.E1004_UNDEFINED_FUNC
		message = "attempted to call a non-function value"
		fix = "ensure the value is a function before calling it"
	case strings.Contains(stderr, "runtime: goroutine stack exceeds"):
		code = codongerror.E9002_STACK_OVERFLOW
		message = "maximum call stack exceeded"
		fix = "check for infinite recursion or add a base case"
	case strings.Contains(stderr, "index out of range"):
		code = codongerror.E1006_INDEX_ERROR
		message = "list index out of bounds"
		fix = "check the list length before accessing by index"
	case strings.Contains(stderr, "integer divide by zero"):
		code = codongerror.E9003_PANIC
		message = "division by zero"
		fix = "ensure divisor is not zero before division"
	case strings.Contains(stderr, "nil pointer dereference"):
		code = codongerror.E9003_PANIC
		message = "nil pointer dereference"
		fix = "check if value is null before accessing"
	default:
		// Use fallback format for unrecognized panics
		return codongerror.FormatFallbackError("runtime panic: " + extractFirstLine(stderr))
	}

	return codongerror.FormatThreeSection(
		code,
		codongerror.ErrorTypeDescription(code),
		message,
		0, 1,
		"",
		fix,
	)
}

// extractFirstLine extracts the first meaningful line from a multi-line string.
func extractFirstLine(s string) string {
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "goroutine") && !strings.HasPrefix(trimmed, "created by") {
			return trimmed
		}
	}
	return s
}

// formatParseError parses and formats a parser error with context.
// Uses the unified three-section format.
func formatParseError(errStr, source string) string {
	info := codongerror.ParseParserError(errStr)
	sourceLine := codongerror.ExtractLineFromSource(source, info.Line)
	return codongerror.FormatThreeSection(
		info.ErrorCode,
		info.ErrorType,
		info.Message,
		info.Line,
		info.Column,
		sourceLine,
		info.FixSuggestion,
	)
}

// translateGoError converts Go compiler errors to Codong error format.
// Always returns a formatted Codong-formatted error, never raw Go errors.
func translateGoError(stderr string) string {
	// Find the first meaningful error line
	for _, line := range strings.Split(stderr, "\n") {
		// Skip non-error lines
		if !strings.Contains(line, "main.go:") {
			continue
		}

		// Use the new FormatGoCompileError function
		return codongerror.FormatGoCompileError(line, "")
	}

	// If no pattern matched, use fallback format
	return codongerror.FormatFallbackError(stderr)
}
