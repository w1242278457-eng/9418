package codongerror

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ANSI color codes for terminal output
const (
	ColorReset   = "\033[0m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorBold    = "\033[1m"
	ColorDim     = "\033[2m"
)

var UseColors = true

func init() {
	// Disable colors if not in a terminal or on Windows (simplified check)
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		UseColors = false
	}
}

func color(code, text string) string {
	if !UseColors {
		return text
	}
	return code + text + ColorReset
}

func colorRed(text string) string     { return color(ColorRed, text) }
func colorGreen(text string) string   { return color(ColorGreen, text) }
func colorYellow(text string) string  { return color(ColorYellow, text) }
func colorBlue(text string) string    { return color(ColorBlue, text) }
func colorMagenta(text string) string { return color(ColorMagenta, text) }
func colorCyan(text string) string    { return color(ColorCyan, text) }
func colorBold(text string) string    { return color(ColorBold, text) }
func colorDim(text string) string     { return color(ColorDim, text) }

// Stage 1 error codes
const (
	// E1xxx - Syntax/Type errors
	E1001_SYNTAX_ERROR        = "E1001_SYNTAX_ERROR"
	E1002_TYPE_MISMATCH       = "E1002_TYPE_MISMATCH"
	E1003_UNDEFINED_VAR       = "E1003_UNDEFINED_VAR"
	E1004_UNDEFINED_FUNC      = "E1004_UNDEFINED_FUNC"
	E1005_INVALID_ARGUMENT    = "E1005_INVALID_ARGUMENT"
	E1006_INDEX_ERROR         = "E1006_INDEX_ERROR"
	E1007_MISSING_PAREN       = "E1007_MISSING_PAREN"
	E1008_MISSING_BRACE       = "E1008_MISSING_BRACE"
	E1009_MISSING_BRACKET     = "E1009_MISSING_BRACKET"
	E1010_UNEXPECTED_TOKEN    = "E1010_UNEXPECTED_TOKEN"
	E1011_DUPLICATE_DECL      = "E1011_DUPLICATE_DECL"
	E1012_INVALID_ASSIGNMENT  = "E1012_INVALID_ASSIGNMENT"

	// E2xxx - Database errors
	E2001_NOT_FOUND              = "E2001_NOT_FOUND"
	E2002_CONNECTION_FAILED      = "E2002_CONNECTION_FAILED"
	E2003_QUERY_ERROR            = "E2003_QUERY_ERROR"
	E2004_DUPLICATE_KEY          = "E2004_DUPLICATE_KEY"
	E2005_MIGRATION_FAILED       = "E2005_MIGRATION_FAILED"
	E2006_TRANSACTION_FAILED     = "E2006_TRANSACTION_FAILED"
	E2007_TIMEOUT                = "E2007_TIMEOUT"
	E2008_TOO_MANY_CONNECTIONS   = "E2008_TOO_MANY_CONNECTIONS"
	E2009_FOREIGN_KEY_VIOLATION  = "E2009_FOREIGN_KEY_VIOLATION"
	E2010_CHECK_VIOLATION        = "E2010_CHECK_VIOLATION"

	// E3xxx - HTTP/Web errors
	E3001_TIMEOUT         = "E3001_TIMEOUT"
	E3002_BIND_FAILED     = "E3002_BIND_FAILED"
	E3003_HTTP_4XX        = "E3003_HTTP_4XX"
	E3004_HTTP_5XX        = "E3004_HTTP_5XX"
	E3005_CONN_FAILED     = "E3005_CONN_FAILED"
	E3006_INVALID_URL     = "E3006_INVALID_URL"
	E3007_ROUTE_ERROR     = "E3007_ROUTE_ERROR"
	E3008_HANDLER_ERROR   = "E3008_HANDLER_ERROR"
	E3009_SERVER_ERROR    = "E3009_SERVER_ERROR"

	// E4xxx - LLM errors
	E4001_LLM_ERROR       = "E4001_LLM_ERROR"
	E4002_RATE_LIMITED     = "E4002_RATE_LIMITED"
	E4003_TOKEN_EXCEEDED   = "E4003_TOKEN_EXCEEDED"
	E4004_MODEL_NOT_FOUND  = "E4004_MODEL_NOT_FOUND"
	E4005_API_KEY_MISSING  = "E4005_API_KEY_MISSING"

	// E5xxx - File/IO errors
	E5001_FILE_NOT_FOUND    = "E5001_FILE_NOT_FOUND"
	E5002_PERMISSION_DENIED = "E5002_PERMISSION_DENIED"
	E5003_FILE_EXISTS       = "E5003_FILE_EXISTS"
	E5004_IS_DIRECTORY      = "E5004_IS_DIRECTORY"
	E5005_NOT_DIRECTORY     = "E5005_NOT_DIRECTORY"
	E5006_DIR_NOT_EMPTY     = "E5006_DIR_NOT_EMPTY"
	E5007_INVALID_PATH      = "E5007_INVALID_PATH"
	E5008_IO_ERROR          = "E5008_IO_ERROR"
	E5009_FILE_TOO_LARGE    = "E5009_FILE_TOO_LARGE"

	// E6xxx - JSON errors
	E6001_PARSE_ERROR     = "E6001_PARSE_ERROR"
	E6002_STRINGIFY_ERROR = "E6002_STRINGIFY_ERROR"
	E6003_INVALID_PATH    = "E6003_INVALID_PATH"

	// E7xxx - Environment errors
	E7001_ENV_NOT_SET        = "E7001_ENV_NOT_SET"
	E7002_ENV_FILE_NOT_FOUND = "E7002_ENV_FILE_NOT_FOUND"
	E7003_ENV_PARSE_ERROR    = "E7003_ENV_PARSE_ERROR"

	// E9xxx - System/Runtime errors
	E9001_OUT_OF_MEMORY  = "E9001_OUT_OF_MEMORY"
	E9002_STACK_OVERFLOW = "E9002_STACK_OVERFLOW"
	E9003_PANIC          = "E9003_PANIC"
	E9004_GOROUTINE_LEAK = "E9004_GOROUTINE_LEAK"

	// E10xxx - Redis errors
	E10001_CONN_FAILED      = "E10001_CONN_FAILED"
	E10002_AUTH_FAILED      = "E10002_AUTH_FAILED"
	E10003_KEY_NOT_FOUND    = "E10003_KEY_NOT_FOUND"
	E10004_LOCK_TIMEOUT     = "E10004_LOCK_TIMEOUT"
	E10005_LOCK_LOST        = "E10005_LOCK_LOST"
	E10006_CLUSTER_ERROR    = "E10006_CLUSTER_ERROR"
	E10007_PIPELINE_FAILED  = "E10007_PIPELINE_FAILED"
	E10008_SCRIPT_ERROR     = "E10008_SCRIPT_ERROR"

	// E12xxx - Image errors
	E12001_UNSUPPORTED_FORMAT = "E12001_UNSUPPORTED_FORMAT"
	E12002_CORRUPT_IMAGE      = "E12002_CORRUPT_IMAGE"
	E12003_TOO_LARGE          = "E12003_TOO_LARGE"
	E12004_INVALID_DIMENSIONS = "E12004_INVALID_DIMENSIONS"
	E12005_FONT_NOT_FOUND     = "E12005_FONT_NOT_FOUND"
	E12006_SAVE_FAILED        = "E12006_SAVE_FAILED"
	E12007_PROCESSING_FAILED  = "E12007_PROCESSING_FAILED"

	// E14xxx - OAuth errors
	E14001_INVALID_STATE        = "E14001_INVALID_STATE"
	E14002_CODE_EXCHANGE_FAILED = "E14002_CODE_EXCHANGE_FAILED"
	E14003_INVALID_TOKEN        = "E14003_INVALID_TOKEN"
	E14004_TOKEN_EXPIRED        = "E14004_TOKEN_EXPIRED"
	E14005_TOKEN_REVOKED        = "E14005_TOKEN_REVOKED"
	E14006_INSUFFICIENT_SCOPE   = "E14006_INSUFFICIENT_SCOPE"
	E14007_PROVIDER_ERROR       = "E14007_PROVIDER_ERROR"
	E14008_PROFILE_FETCH_FAILED = "E14008_PROFILE_FETCH_FAILED"
	E14009_FORBIDDEN            = "E14009_FORBIDDEN"
	E14010_PKCE_FAILED          = "E14010_PKCE_FAILED"
)

// OutputFormat controls the global error output format ("json" or "compact").
var OutputFormat = "json"

// CodongError is the standard error type for all Codong errors.
type CodongError struct {
	Source   string         `json:"error"`
	Code     string         `json:"code"`
	Message  string         `json:"message"`
	Fix      string         `json:"fix"`
	Retry    bool           `json:"retry"`
	Docs     string         `json:"docs"`
	Context  map[string]any `json:"context,omitempty"`
	Stack    []string       `json:"stack,omitempty"`
	CausedBy *CodongError   `json:"caused_by,omitempty"`
}

// Error implements the Go error interface.
func (e *CodongError) Error() string {
	s := fmt.Sprintf("[%s] %s", e.Code, e.Message)
	if e.Fix != "" {
		s += fmt.Sprintf("\n  fix: %s", e.Fix)
	}
	return s
}

// IsError returns true, identifying this as a Codong error object (not a regular map).
func (e *CodongError) IsError() bool { return true }

// Option is a functional option for New().
type Option func(*CodongError)

func WithFix(fix string) Option       { return func(e *CodongError) { e.Fix = fix } }
func WithRetry(retry bool) Option     { return func(e *CodongError) { e.Retry = retry } }
func WithContext(ctx map[string]any) Option { return func(e *CodongError) { e.Context = ctx } }
func WithDocs(docs string) Option     { return func(e *CodongError) { e.Docs = docs } }

// New creates a new CodongError.
func New(code, message string, opts ...Option) *CodongError {
	e := &CodongError{
		Source:  sourceFromCode(code),
		Code:    code,
		Message: message,
		Docs:    fmt.Sprintf("codong.org/errors#%s", code),
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Wrap wraps an error with additional context, forming an error chain.
func Wrap(err *CodongError, context string) *CodongError {
	return &CodongError{
		Source:   err.Source,
		Code:     err.Code,
		Message:  fmt.Sprintf("%s: %s", context, err.Message),
		Fix:      err.Fix,
		Retry:    err.Retry,
		Docs:     err.Docs,
		CausedBy: err,
	}
}

// Is checks if an error matches a code, walking the error chain.
func Is(err *CodongError, code string) bool {
	for e := err; e != nil; e = e.CausedBy {
		if e.Code == code {
			return true
		}
	}
	return false
}

// Unwrap returns the caused_by error, or nil.
func Unwrap(err *CodongError) *CodongError {
	if err == nil {
		return nil
	}
	return err.CausedBy
}

// ToJSON serializes the error to JSON.
func ToJSON(err *CodongError) string {
	b, _ := json.Marshal(err)
	return string(b)
}

// ToCompact serializes to compact pipe-delimited format.
func ToCompact(err *CodongError) string {
	parts := []string{
		fmt.Sprintf("err_code:%s", err.Code),
		fmt.Sprintf("src:%s", err.Source),
		fmt.Sprintf("msg:%s", err.Message),
		fmt.Sprintf("fix:%s", err.Fix),
		fmt.Sprintf("retry:%t", err.Retry),
	}
	if len(err.Context) > 0 {
		ctxParts := []string{}
		for k, v := range err.Context {
			ctxParts = append(ctxParts, fmt.Sprintf("%s=%v", k, v))
		}
		parts = append(parts, fmt.Sprintf("ctx:%s", strings.Join(ctxParts, ",")))
	}
	return strings.Join(parts, "|")
}

// FromJSON deserializes from JSON.
func FromJSON(data string) (*CodongError, error) {
	var e CodongError
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		return nil, fmt.Errorf("invalid error JSON: %w", err)
	}
	return &e, nil
}

// FromCompact deserializes from compact format.
func FromCompact(str string) (*CodongError, error) {
	e := &CodongError{}
	parts := strings.Split(str, "|")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		idx := strings.Index(part, ":")
		if idx < 0 {
			continue
		}
		key := part[:idx]
		val := part[idx+1:]
		switch key {
		case "err_code":
			e.Code = val
		case "src":
			e.Source = val
		case "msg":
			e.Message = val
		case "fix":
			e.Fix = val
		case "retry":
			e.Retry = val == "true"
		}
	}
	if e.Code == "" {
		return nil, fmt.Errorf("invalid compact format: missing err_code")
	}
	e.Docs = fmt.Sprintf("codong.org/errors#%s", e.Code)
	return e, nil
}

// SetFormat sets the global error output format.
func SetFormat(format string) {
	if format == "json" || format == "compact" {
		OutputFormat = format
	}
}

// FormatError formats an error using the current global format.
func FormatError(err *CodongError) string {
	if OutputFormat == "compact" {
		return ToCompact(err)
	}
	return ToJSON(err)
}

// sourceFromCode extracts the error source category from a code prefix.
func sourceFromCode(code string) string {
	if len(code) < 2 {
		return "unknown"
	}
	// Handle multi-digit prefixes (E10xxx, E12xxx, E14xxx)
	if strings.HasPrefix(code, "E10") {
		return "redis"
	}
	if strings.HasPrefix(code, "E12") {
		return "image"
	}
	if strings.HasPrefix(code, "E14") {
		return "oauth"
	}
	switch code[1] {
	case '1':
		return "syntax"
	case '2':
		return "db"
	case '3':
		return "http"
	case '4':
		return "llm"
	case '5':
		return "fs"
	case '6':
		return "json"
	case '7':
		return "env"
	case '9':
		return "runtime"
	default:
		return "unknown"
	}
}

// ErrorTypeDescription returns a human-readable description for an error code.
func ErrorTypeDescription(code string) string {
	switch code {
	case E1001_SYNTAX_ERROR:
		return "语法错误"
	case E1002_TYPE_MISMATCH:
		return "类型不匹配"
	case E1003_UNDEFINED_VAR:
		return "未定义的变量"
	case E1004_UNDEFINED_FUNC:
		return "未定义的函数"
	case E1005_INVALID_ARGUMENT:
		return "无效的参数"
	case E1006_INDEX_ERROR:
		return "索引越界"
	case E1007_MISSING_PAREN:
		return "缺少括号"
	case E1008_MISSING_BRACE:
		return "缺少大括号"
	case E1009_MISSING_BRACKET:
		return "缺少方括号"
	case E1010_UNEXPECTED_TOKEN:
		return "意外的符号"
	case E1011_DUPLICATE_DECL:
		return "重复声明"
	case E1012_INVALID_ASSIGNMENT:
		return "无效的赋值"
	case E2001_NOT_FOUND:
		return "记录未找到"
	case E2002_CONNECTION_FAILED:
		return "数据库连接失败"
	case E2003_QUERY_ERROR:
		return "查询错误"
	case E3001_TIMEOUT:
		return "超时"
	case E3003_HTTP_4XX:
		return "客户端错误"
	case E3004_HTTP_5XX:
		return "服务器错误"
	case E5001_FILE_NOT_FOUND:
		return "文件未找到"
	case E5002_PERMISSION_DENIED:
		return "权限不足"
	case E6001_PARSE_ERROR:
		return "JSON 解析错误"
	case E9002_STACK_OVERFLOW:
		return "栈溢出"
	case E9003_PANIC:
		return "运行时错误"
	default:
		return "错误"
	}
}

// ErrorIcon returns an emoji/icon for an error code.
func ErrorIcon(code string) string {
	switch code[:2] {
	case "E1":
		return "✏️"
	case "E2":
		return "🗄️"
	case "E3":
		return "🌐"
	case "E4":
		return "🤖"
	case "E5":
		return "📁"
	case "E6":
		return "📋"
	case "E7":
		return "⚙️"
	case "E9":
		return "💥"
	default:
		return "❌"
	}
}

// ParseError contains detailed information about a parse error.
type ParseError struct {
	Line       int
	Column     int
	Message    string
	Expected   string
	Got        string
	SourceLine string
	SourceCode string
}

// FormatParseError formats a parse error with context and color.
func FormatParseError(err *ParseError) string {
	var builder strings.Builder

	// Header
	builder.WriteString(colorRed(colorBold("错误")) + " ")
	builder.WriteString(colorCyan(ErrorTypeDescription(E1001_SYNTAX_ERROR)) + " ")
	builder.WriteString(colorDim(fmt.Sprintf("(第 %d 行, 第 %d 列)", err.Line, err.Column)))
	builder.WriteString("\n\n")

	// Show source code context
	if err.SourceLine != "" {
		// Line number
		lineNum := fmt.Sprintf("%4d | ", err.Line)
		builder.WriteString(colorDim(lineNum))
		builder.WriteString(err.SourceLine)
		builder.WriteString("\n")

		// Pointer
		pointer := strings.Repeat(" ", len(lineNum)-1)
		if err.Column > 0 {
			pointer += strings.Repeat(" ", err.Column-1)
		}
		pointer += colorRed("^")
		if err.Got != "" {
			pointer += colorRed("  这里")
		}
		builder.WriteString(pointer)
		builder.WriteString("\n\n")
	}

	// Message
	builder.WriteString(colorBold("说明: "))
	builder.WriteString(err.Message)
	if err.Expected != "" && err.Got != "" {
		builder.WriteString(colorDim(fmt.Sprintf("\n       期望: %s, 实际: %s", err.Expected, err.Got)))
	}

	// Fix suggestion
	if fix := suggestFixForParseError(err); fix != "" {
		builder.WriteString("\n\n")
		builder.WriteString(colorGreen(colorBold("建议: ")))
		builder.WriteString(fix)
	}

	return builder.String()
}

// suggestFixForParseError provides helpful fix suggestions.
func suggestFixForParseError(err *ParseError) string {
	msgLower := strings.ToLower(err.Message)
	gotLower := strings.ToLower(err.Got)

	switch {
	case strings.Contains(msgLower, "expected") && strings.Contains(msgLower, "rparen"):
		return "检查是否缺少右括号 `)`"
	case strings.Contains(msgLower, "expected") && strings.Contains(msgLower, "rbrace"):
		return "检查是否缺少右大括号 `}`"
	case strings.Contains(msgLower, "expected") && strings.Contains(msgLower, "rbracket"):
		return "检查是否缺少右方括号 `]`"
	case strings.Contains(msgLower, "expected") && strings.Contains(msgLower, "identifier"):
		return "这里需要一个变量名或函数名"
	case strings.Contains(msgLower, "var") || strings.Contains(msgLower, "let"):
		return "Codong 不使用 `var` 或 `let`，直接赋值即可: x = value"
	case gotLower == ";" || strings.Contains(err.Got, ";"):
		return "Codong 语句不需要分号结尾"
	case strings.Contains(err.Message, "assignment"):
		return "赋值操作符左边需要是变量名"
	case strings.Contains(msgLower, "unexpected"):
		return "检查此处的语法是否正确"
	default:
		return ""
	}
}

// RuntimeError contains detailed information about a runtime error.
type RuntimeError struct {
	Code       string
	Message    string
	Line       int
	Column     int
	SourceLine string
	Fix        string
	VarName    string
	FuncName   string
}

// FormatRuntimeError formats a runtime error with context and color.
func FormatRuntimeError(err *RuntimeError) string {
	var builder strings.Builder

	// Header
	icon := ErrorIcon(err.Code)
	builder.WriteString(icon + " ")
	builder.WriteString(colorRed(colorBold(ErrorTypeDescription(err.Code))))
	if err.Line > 0 {
		builder.WriteString(colorDim(fmt.Sprintf(" (第 %d 行)", err.Line)))
	}
	builder.WriteString("\n\n")

	// Show source code context
	if err.SourceLine != "" && err.Line > 0 {
		lineNum := fmt.Sprintf("%4d | ", err.Line)
		builder.WriteString(colorDim(lineNum))
		builder.WriteString(err.SourceLine)
		builder.WriteString("\n\n")
	}

	// Message
	builder.WriteString(colorBold("说明: "))
	if err.VarName != "" {
		builder.WriteString(fmt.Sprintf("变量 '%s' 未定义", err.VarName))
	} else if err.FuncName != "" {
		builder.WriteString(fmt.Sprintf("函数 '%s' 未定义", err.FuncName))
	} else {
		builder.WriteString(err.Message)
	}

	// Fix suggestion
	if err.Fix != "" {
		builder.WriteString("\n\n")
		builder.WriteString(colorGreen(colorBold("建议: ")))
		builder.WriteString(err.Fix)
	} else if err.VarName != "" {
		builder.WriteString("\n\n")
		builder.WriteString(colorGreen(colorBold("建议: ")))
		builder.WriteString(fmt.Sprintf("在使用前声明变量: %s = value", err.VarName))
	}

	// Error code reference
	builder.WriteString("\n\n")
	builder.WriteString(colorDim(fmt.Sprintf("错误码: %s | 文档: codong.org/errors#%s", err.Code, err.Code)))

	return builder.String()
}

// FormatErrorPretty formats an error in a human-readable, colored way.
func FormatErrorPretty(err *CodongError) string {
	var builder strings.Builder

	// Header
	icon := ErrorIcon(err.Code)
	builder.WriteString(icon + " ")
	builder.WriteString(colorRed(colorBold(err.Code)))
	builder.WriteString(" ")
	builder.WriteString(colorCyan(ErrorTypeDescription(err.Code)))
	builder.WriteString("\n\n")

	// Message
	builder.WriteString(colorBold("消息: "))
	builder.WriteString(err.Message)

	// Fix
	if err.Fix != "" {
		builder.WriteString("\n\n")
		builder.WriteString(colorGreen(colorBold("建议: ")))
		builder.WriteString(err.Fix)
	}

	// Context
	if len(err.Context) > 0 {
		builder.WriteString("\n\n")
		builder.WriteString(colorBold("上下文:\n"))
		for k, v := range err.Context {
			builder.WriteString(fmt.Sprintf("  %s: %v\n", k, v))
		}
	}

	// Docs
	builder.WriteString("\n")
	builder.WriteString(colorDim(fmt.Sprintf("文档: %s", err.Docs)))

	return builder.String()
}

// ExtractLineFromSource extracts a specific line from source code.
func ExtractLineFromSource(source string, lineNum int) string {
	lines := strings.Split(source, "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return ""
	}
	return lines[lineNum-1]
}

// ExtractSourceContext extracts source code context around an error.
func ExtractSourceContext(source string, lineNum, contextLines int) (before []string, current string, after []string) {
	lines := strings.Split(source, "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return nil, "", nil
	}

	zeroIdx := lineNum - 1
	start := max(0, zeroIdx-contextLines)
	end := min(len(lines), zeroIdx+contextLines+1)

	for i := start; i < zeroIdx; i++ {
		before = append(before, lines[i])
	}
	current = lines[zeroIdx]
	for i := zeroIdx + 1; i < end; i++ {
		after = append(after, lines[i])
	}

	return before, current, after
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ParseErrorInfo contains parsed information from a parser error string.
type ParseErrorInfo struct {
	Line       int
	Column     int
	Message    string
	Expected   string
	Got        string
	ErrorCode  string
	ErrorType  string
	FixSuggestion string
}

// ParseParserError parses a parser error string into structured info.
// Parser errors format: "line X: expected Y, got Z" or "line X: message"
func ParseParserError(errStr string) *ParseErrorInfo {
	info := &ParseErrorInfo{
		Line:      1,
		Column:    1,
		ErrorCode: E1001_SYNTAX_ERROR,
		ErrorType: "语法错误",
	}

	// Extract line number
	lineRe := lineNumberRegexp()
	if matches := lineRe.FindStringSubmatch(errStr); len(matches) > 1 {
		if lineNum, err := strconv.Atoi(matches[1]); err == nil {
			info.Line = lineNum
		}
	}

	// Parse "expected Y, got Z" pattern
	expectedRe := expectedGotRegexp()
	if matches := expectedRe.FindStringSubmatch(errStr); len(matches) > 2 {
		info.Expected = matches[1]
		info.Got = matches[2]

		// Classify based on expected/got
		classifyByToken(info)
	}

	// Clean up message - remove "line X: " prefix
	msg := errStr
	if idx := strings.Index(msg, ": "); idx != -1 {
		msg = strings.TrimSpace(msg[idx+1:])
	}
	info.Message = msg

	// Classify based on message content
	classifyByMessage(info)

	// Generate fix suggestion
	info.FixSuggestion = generateFixSuggestion(info)

	return info
}

func lineNumberRegexp() *regexp.Regexp {
	return regexp.MustCompile(`line (\d+)`)
}

func expectedGotRegexp() *regexp.Regexp {
	return regexp.MustCompile(`expected ([^,]+), got ([^)]+)`)
}

// classifyByToken classifies error based on expected/got tokens.
func classifyByToken(info *ParseErrorInfo) {
	expected := strings.ToLower(info.Expected)
	got := strings.ToLower(info.Got)

	switch {
	case expected == "rparen" || expected == ")":
		info.ErrorCode = E1007_MISSING_PAREN
		info.ErrorType = "缺少圆括号"
	case expected == "rbrace" || expected == "}":
		info.ErrorCode = E1008_MISSING_BRACE
		info.ErrorType = "缺少大括号"
	case expected == "rbracket" || expected == "]":
		info.ErrorCode = E1009_MISSING_BRACKET
		info.ErrorType = "缺少方括号"
	case got == "eof":
		info.ErrorCode = E1010_UNEXPECTED_TOKEN
		info.ErrorType = "意外的文件结束"
	case strings.Contains(got, "ident") || strings.Contains(got, "identifier"):
		info.ErrorCode = E1010_UNEXPECTED_TOKEN
		info.ErrorType = "意外的标识符"
	default:
		info.ErrorCode = E1010_UNEXPECTED_TOKEN
		info.ErrorType = "意外的符号"
	}
}

// classifyByMessage classifies error based on message content.
func classifyByMessage(info *ParseErrorInfo) {
	msg := strings.ToLower(info.Message)

	switch {
	case strings.Contains(msg, "var") && strings.Contains(msg, "not a codong keyword"):
		info.ErrorCode = E1001_SYNTAX_ERROR
		info.ErrorType = "不支持的语法"
	case strings.Contains(msg, "let") && strings.Contains(msg, "not a codong keyword"):
		info.ErrorCode = E1001_SYNTAX_ERROR
		info.ErrorType = "不支持的语法"
	case strings.Contains(msg, "invalid assignment target"):
		info.ErrorCode = E1012_INVALID_ASSIGNMENT
		info.ErrorType = "无效的赋值"
	case strings.Contains(msg, "expected catch"):
		info.ErrorCode = E1008_MISSING_BRACE
		info.ErrorType = "缺少 catch 块"
	case strings.Contains(msg, "expected 'from'"):
		info.ErrorCode = E1010_UNEXPECTED_TOKEN
		info.ErrorType = "缺少 from 关键字"
	case strings.Contains(msg, "no prefix parse function"):
		info.ErrorCode = E1010_UNEXPECTED_TOKEN
		info.ErrorType = "无法解析的符号"
	case strings.Contains(msg, "could not parse") && strings.Contains(msg, "as number"):
		info.ErrorCode = E1001_SYNTAX_ERROR
		info.ErrorType = "数字格式错误"
	}
}

// generateFixSuggestion generates a fix suggestion based on error info.
func generateFixSuggestion(info *ParseErrorInfo) string {
	switch info.ErrorCode {
	case E1007_MISSING_PAREN:
		return "检查是否缺少右括号 `)`，确保所有左括号都有对应的右括号"
	case E1008_MISSING_BRACE:
		return "检查是否缺少右大括号 `}`，确保所有左大括号都有对应的右大括号"
	case E1009_MISSING_BRACKET:
		return "检查是否缺少右方括号 `]`，确保所有左方括号都有对应的右方括号"
	case E1010_UNEXPECTED_TOKEN:
		if strings.ToLower(info.Got) == "eof" {
			return "代码在预期结束前就结束了，检查是否缺少闭合符号或语句不完整"
		}
		return fmt.Sprintf("此处出现了意外的符号 '%s'，检查语法是否正确", info.Got)
	case E1012_INVALID_ASSIGNMENT:
		return "赋值操作符左边必须是变量名、属性访问或索引访问"
	case E1001_SYNTAX_ERROR:
		if strings.Contains(info.Message, "var") || strings.Contains(info.Message, "let") {
			return "Codong 不使用 `var` 或 `let` 声明变量，直接赋值即可: x = value"
		}
		if strings.Contains(info.Message, "could not parse") {
			return "检查数字格式是否正确"
		}
		return "检查语法是否正确"
	default:
		return ""
	}
}

// FormatThreeSection formats an error in the standard three-section format:
// 1. Error type/code
// 2. Source location (line/col + code snippet + pointer)
// 3. Fix suggestion
func FormatThreeSection(code, errorType, message string, line, col int, sourceLine string, fix string) string {
	var builder strings.Builder

	// Section 1: Error type/code
	builder.WriteString(colorRed(colorBold("错误")) + " ")
	builder.WriteString(colorCyan(errorType))
	builder.WriteString(colorDim(fmt.Sprintf(" [%s]", code)))
	if line > 0 {
		builder.WriteString(colorDim(fmt.Sprintf(" (第 %d 行)", line)))
	}
	builder.WriteString("\n\n")

	// Section 2: Source location with code snippet
	if sourceLine != "" && line > 0 {
		// Line number prefix
		linePrefix := fmt.Sprintf("%4d | ", line)
		builder.WriteString(colorDim(linePrefix))
		builder.WriteString(sourceLine)
		builder.WriteString("\n")

		// Pointer
		pointerPrefix := strings.Repeat(" ", len(linePrefix)-1)
		if col > 0 && col <= len(sourceLine)+1 {
			pointerPrefix += strings.Repeat(" ", col-1)
		}
		pointerPrefix += colorRed("^")
		builder.WriteString(pointerPrefix)
		builder.WriteString("\n\n")
	}

	// Message
	if message != "" {
		builder.WriteString(colorBold("说明: "))
		builder.WriteString(message)
		builder.WriteString("\n")
	}

	// Section 3: Fix suggestion
	if fix != "" {
		builder.WriteString("\n")
		builder.WriteString(colorGreen(colorBold("建议: ")))
		builder.WriteString(fix)
		builder.WriteString("\n")
	}

	return builder.String()
}

// FormatGoCompileError formats a Go compile error into user-friendly format.
// This is used when Go compilation fails (e.g., undefined variable in run mode).
func FormatGoCompileError(goErrorMsg, codongSource string) string {
	// Parse Go error: "./main.go:123:45: undefined: xyz"
	// Or: "./main.go:123:45: other error"

	info := &RuntimeError{
		Code:    E1001_SYNTAX_ERROR,
		Message: goErrorMsg,
	}

	// Try to extract line:col from Go error
	lineColRe := regexp.MustCompile(`main\.go:(\d+):(\d+):\s*(.+)`)
	if matches := lineColRe.FindStringSubmatch(goErrorMsg); len(matches) >= 4 {
		lineNum, _ := strconv.Atoi(matches[1])
		colNum, _ := strconv.Atoi(matches[2])
		msg := strings.TrimSpace(matches[3])

		info.Line = lineNum
		info.Column = colNum
		info.Message = msg

		// Classify based on message
		switch {
		case strings.Contains(msg, "undefined:"):
			varName := strings.TrimSpace(strings.TrimPrefix(msg, "undefined:"))
			info.VarName = varName

			// Check for common user mistakes
			switch varName {
			case "_len", "len":
				info.Code = E1004_UNDEFINED_FUNC
				info.Message = "len() 不是 Codong 内置函数"
				info.Fix = "使用 .len() 方法代替: items.len()"
			case "console":
				info.Code = E1004_UNDEFINED_FUNC
				info.Message = "console.log() 不是 Codong 内置函数"
				info.Fix = "使用 print() 代替: print(\"你的消息\")"
			case "log":
				info.Code = E1004_UNDEFINED_FUNC
				info.Message = "log() 不是 Codong 内置函数"
				info.Fix = "使用 print() 代替: print(\"你的消息\")"
			default:
				info.Code = E1003_UNDEFINED_VAR
				info.Message = fmt.Sprintf("变量 '%s' 未定义", varName)
				info.Fix = fmt.Sprintf("在使用前声明变量: %s = value", varName)
			}

		case strings.Contains(msg, "declared and not used:"):
			varName := strings.TrimSpace(strings.TrimPrefix(msg, "declared and not used:"))
			info.Code = E1001_SYNTAX_ERROR
			info.Message = fmt.Sprintf("变量 '%s' 声明但未使用", varName)
			info.Fix = fmt.Sprintf("使用该变量或删除声明: %s", varName)

		case strings.Contains(msg, "too many return values"):
			info.Code = E1001_SYNTAX_ERROR
			info.Message = "返回值数量不匹配"
			info.Fix = "检查函数返回值数量是否与定义一致"

		case strings.Contains(msg, "cannot use"):
			info.Code = E1002_TYPE_MISMATCH
			info.Message = "类型不匹配"
			info.Fix = "检查变量类型是否正确"
		}
	}

	// Extract source line if available
	if codongSource != "" && info.Line > 0 {
		// Note: Go line numbers may not map directly to Codong line numbers
		// because of the runtime wrapper. We need to be careful here.
		// For now, we'll just use what we have.
		lines := strings.Split(codongSource, "\n")
		if info.Line <= len(lines) {
			info.SourceLine = lines[info.Line-1]
		}
	}

	return FormatRuntimeError(info)
}

// FormatFallbackError formats any unrecognized error into a readable format.
// This ensures we never pass raw Go errors directly to the user.
func FormatFallbackError(errMsg string) string {
	return FormatThreeSection(
		E9003_PANIC,
		"运行时错误",
		errMsg,
		0, 1,
		"",
		"检查代码逻辑是否正确，或查看详细错误信息",
	)
}

// FormatEvalError formats an interpreter error (eval mode) consistently.
func FormatEvalError(errCode, message string, line int, sourceLine, fix string) string {
	errorType := ErrorTypeDescription(errCode)
	if errorType == "错误" {
		errorType = "解释器错误"
	}
	return FormatThreeSection(errCode, errorType, message, line, 1, sourceLine, fix)
}

// TokenDisplayName returns a human-readable name for a token type.
func TokenDisplayName(token string) string {
	token = strings.ToUpper(strings.TrimSpace(token))
	switch token {
	case "RPAREN", ")":
		return "右括号 `)`"
	case "LPAREN", "(":
		return "左括号 `(`"
	case "RBRACE", "}":
		return "右大括号 `}`"
	case "LBRACE", "{":
		return "左大括号 `{`"
	case "RBRACKET", "]":
		return "右方括号 `]`"
	case "LBRACKET", "[":
		return "左方括号 `[`"
	case "IDENT", "IDENTIFIER":
		return "标识符"
	case "NUMBER":
		return "数字"
	case "STRING":
		return "字符串"
	case "EOF":
		return "文件结束"
	case "NEWLINE":
		return "换行符"
	case "SEMICOLON", ";":
		return "分号"
	case "COMMA", ",":
		return "逗号"
	case "ASSIGN", "=":
		return "赋值符 `=`"
	case "PLUS", "+":
		return "加号 `+`"
	case "MINUS", "-":
		return "减号 `-`"
	case "ASTERISK", "*":
		return "乘号 `*`"
	case "SLASH", "/":
		return "除号 `/`"
	default:
		return fmt.Sprintf("符号 `%s`", token)
	}
}
