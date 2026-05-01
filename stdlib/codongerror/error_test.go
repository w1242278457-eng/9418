package codongerror

import (
	"strings"
	"testing"
)

// TestParseParserError_MissingParen tests detection of missing closing parenthesis.
func TestParseParserError_MissingParen(t *testing.T) {
	errStr := "line 3: expected ), got ;"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1007_MISSING_PAREN {
		t.Errorf("Expected error code %s, got %s", E1007_MISSING_PAREN, info.ErrorCode)
	}
	if info.Line != 3 {
		t.Errorf("Expected line 3, got %d", info.Line)
	}
	if info.Got != ";" {
		t.Errorf("Expected got ';', got '%s'", info.Got)
	}
	if !strings.Contains(info.Message, "expected") {
		t.Errorf("Expected message to contain 'expected', got: %s", info.Message)
	}
}

// TestParseParserError_MissingBrace tests detection of missing closing brace.
func TestParseParserError_MissingBrace(t *testing.T) {
	errStr := "line 5: expected }, got EOF"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1008_MISSING_BRACE {
		t.Errorf("Expected error code %s, got %s", E1008_MISSING_BRACE, info.ErrorCode)
	}
	if info.Line != 5 {
		t.Errorf("Expected line 5, got %d", info.Line)
	}
}

// TestParseParserError_MissingBracket tests detection of missing closing bracket.
func TestParseParserError_MissingBracket(t *testing.T) {
	errStr := "line 2: expected ], got NEWLINE"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1009_MISSING_BRACKET {
		t.Errorf("Expected error code %s, got %s", E1009_MISSING_BRACKET, info.ErrorCode)
	}
}

// TestParseParserError_UnexpectedToken tests detection of unexpected token.
func TestParseParserError_UnexpectedToken(t *testing.T) {
	errStr := "line 4: expected IDENT, got 123"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1010_UNEXPECTED_TOKEN {
		t.Errorf("Expected error code %s, got %s", E1010_UNEXPECTED_TOKEN, info.ErrorCode)
	}
}

// TestParseParserError_VarKeyword tests detection of var/let keyword usage.
func TestParseParserError_VarKeyword(t *testing.T) {
	errStr := "line 1: 'var' is not a Codong keyword. Assign directly: x = value, or use 'const x = value'"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1001_SYNTAX_ERROR {
		t.Errorf("Expected error code %s, got %s", E1001_SYNTAX_ERROR, info.ErrorCode)
	}
	if !strings.Contains(info.FixSuggestion, "var") {
		t.Errorf("Expected fix to mention 'var', got: %s", info.FixSuggestion)
	}
}

// TestParseParserError_InvalidAssignment tests detection of invalid assignment.
func TestParseParserError_InvalidAssignment(t *testing.T) {
	errStr := "line 6: invalid assignment target"
	info := ParseParserError(errStr)

	if info.ErrorCode != E1012_INVALID_ASSIGNMENT {
		t.Errorf("Expected error code %s, got %s", E1012_INVALID_ASSIGNMENT, info.ErrorCode)
	}
}

// TestFormatThreeSection tests the unified three-section output format.
func TestFormatThreeSection(t *testing.T) {
	output := FormatThreeSection(
		E1007_MISSING_PAREN,
		"缺少圆括号",
		"expected ), got ;",
		3,
		10,
		`print("hello"`,
		"检查是否缺少右括号 `)`",
	)

	// Check that output contains all three sections
	if !strings.Contains(output, "错误") {
		t.Errorf("Expected output to contain '错误' header")
	}
	if !strings.Contains(output, E1007_MISSING_PAREN) {
		t.Errorf("Expected output to contain error code")
	}
	if !strings.Contains(output, `print("hello"`) {
		t.Errorf("Expected output to contain source line")
	}
	if !strings.Contains(output, "^") {
		t.Errorf("Expected output to contain pointer")
	}
	if !strings.Contains(output, "检查") {
		t.Errorf("Expected output to contain fix suggestion")
	}
}

// TestFormatGoCompileError_UndefinedVar tests Go compile error formatting for undefined var.
func TestFormatGoCompileError_UndefinedVar(t *testing.T) {
	goError := "./main.go:15:2: undefined: myVar"
	output := FormatGoCompileError(goError, "")

	if !strings.Contains(output, E1003_UNDEFINED_VAR) && !strings.Contains(output, "未定义的变量") {
		t.Errorf("Expected output to indicate undefined variable, got: %s", output)
	}
	if !strings.Contains(output, "myVar") {
		t.Errorf("Expected output to contain variable name 'myVar', got: %s", output)
	}
}

// TestFormatGoCompileError_UndefinedFuncCommon tests common undefined function patterns.
func TestFormatGoCompileError_UndefinedFuncCommon(t *testing.T) {
	testCases := []struct {
		name     string
		goError  string
		expected string
	}{
		{
			name:     "len function",
			goError:  "./main.go:10:5: undefined: len",
			expected: "len()",
		},
		{
			name:     "console function",
			goError:  "./main.go:10:5: undefined: console",
			expected: "console.log()",
		},
		{
			name:     "log function",
			goError:  "./main.go:10:5: undefined: log",
			expected: "log()",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output := FormatGoCompileError(tc.goError, "")
			if !strings.Contains(output, tc.expected) {
				t.Errorf("Expected output to contain '%s', got: %s", tc.expected, output)
			}
		})
	}
}

// TestFormatFallbackError tests the fallback error format.
func TestFormatFallbackError(t *testing.T) {
	rawError := "some unrecognized Go error message"
	output := FormatFallbackError(rawError)

	if !strings.Contains(output, E9003_PANIC) {
		t.Errorf("Expected fallback to use E9003_PANIC, got: %s", output)
	}
	if !strings.Contains(output, rawError) {
		t.Errorf("Expected fallback to contain original error, got: %s", output)
	}
}

// TestExtractLineFromSource tests line extraction from source code.
func TestExtractLineFromSource(t *testing.T) {
	source := `line1
line2
line3`

	testCases := []struct {
		lineNum  int
		expected string
	}{
		{lineNum: 1, expected: "line1"},
		{lineNum: 2, expected: "line2"},
		{lineNum: 3, expected: "line3"},
		{lineNum: 0, expected: ""},
		{lineNum: 10, expected: ""},
	}

	for _, tc := range testCases {
		result := ExtractLineFromSource(source, tc.lineNum)
		if result != tc.expected {
			t.Errorf("Line %d: expected '%s', got '%s'", tc.lineNum, tc.expected, result)
		}
	}
}

// TestTokenDisplayName tests token display name conversion.
func TestTokenDisplayName(t *testing.T) {
	testCases := []struct {
		token    string
		expected string
	}{
		{token: "RPAREN", expected: "右括号"},
		{token: "RBRACE", expected: "右大括号"},
		{token: "RBRACKET", expected: "右方括号"},
		{token: "IDENT", expected: "标识符"},
		{token: "EOF", expected: "文件结束"},
		{token: "UNKNOWN", expected: "符号"},
	}

	for _, tc := range testCases {
		result := TokenDisplayName(tc.token)
		if !strings.Contains(result, tc.expected) {
			t.Errorf("Token '%s': expected to contain '%s', got '%s'", tc.token, tc.expected, result)
		}
	}
}

// TestErrorTypeDescription tests error type descriptions.
func TestErrorTypeDescription(t *testing.T) {
	testCases := []struct {
		code     string
		expected string
	}{
		{code: E1001_SYNTAX_ERROR, expected: "语法错误"},
		{code: E1003_UNDEFINED_VAR, expected: "未定义的变量"},
		{code: E1004_UNDEFINED_FUNC, expected: "未定义的函数"},
		{code: E1007_MISSING_PAREN, expected: "缺少括号"},
		{code: E1008_MISSING_BRACE, expected: "缺少大括号"},
		{code: E1009_MISSING_BRACKET, expected: "缺少方括号"},
		{code: E1010_UNEXPECTED_TOKEN, expected: "意外的符号"},
	}

	for _, tc := range testCases {
		result := ErrorTypeDescription(tc.code)
		if result != tc.expected {
			t.Errorf("Code '%s': expected '%s', got '%s'", tc.code, tc.expected, result)
		}
	}
}

// TestFormatEvalError tests eval mode error formatting.
func TestFormatEvalError(t *testing.T) {
	output := FormatEvalError(
		E1003_UNDEFINED_VAR,
		"变量 'x' 未定义",
		5,
		"print(x)",
		"声明变量 x 后再使用",
	)

	if !strings.Contains(output, E1003_UNDEFINED_VAR) {
		t.Errorf("Expected output to contain error code, got: %s", output)
	}
	if !strings.Contains(output, "未定义的变量") {
		t.Errorf("Expected output to contain error type, got: %s", output)
	}
	if !strings.Contains(output, "print(x)") {
		t.Errorf("Expected output to contain source line, got: %s", output)
	}
}

// TestFormatRuntimeError tests runtime error formatting.
func TestFormatRuntimeError(t *testing.T) {
	err := &RuntimeError{
		Code:       E1003_UNDEFINED_VAR,
		Message:    "variable 'x' is not defined",
		Line:       5,
		Column:     10,
		SourceLine: "print(x)",
		Fix:        "declare x before using it",
		VarName:    "x",
	}

	output := FormatRuntimeError(err)

	if !strings.Contains(output, "x") {
		t.Errorf("Expected output to contain variable name, got: %s", output)
	}
	if !strings.Contains(output, "未定义的变量") {
		t.Errorf("Expected output to contain error type, got: %s", output)
	}
}
