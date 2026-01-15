package parser

import (
	"testing"
)

// TestLexerBasicTokens tests basic token recognition
func TestLexerBasicTokens(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []TokenType
	}{
		{
			name:     "braces",
			input:    "{ }",
			expected: []TokenType{TokenLBrace, TokenRBrace, TokenEOF},
		},
		{
			name:     "parentheses",
			input:    "( )",
			expected: []TokenType{TokenLParen, TokenRParen, TokenEOF},
		},
		{
			name:     "brackets",
			input:    "[ ]",
			expected: []TokenType{TokenLBracket, TokenRBracket, TokenEOF},
		},
		{
			name:     "angles",
			input:    "< >",
			expected: []TokenType{TokenLAngle, TokenRAngle, TokenEOF},
		},
		{
			name:     "punctuation",
			input:    "; : , ? =",
			expected: []TokenType{TokenSemicolon, TokenColon, TokenComma, TokenQuestion, TokenEquals, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			for i, expected := range tt.expected {
				token := lexer.NextToken()
				if token.Type != expected {
					t.Errorf("token %d: expected %v, got %v", i, expected, token.Type)
				}
			}
		})
	}
}

// TestLexerKeywords tests keyword recognition
func TestLexerKeywords(t *testing.T) {
	tests := []struct {
		keyword  string
		expected TokenType
	}{
		{"namespace", TokenNamespace},
		{"dictionary", TokenDictionary},
		{"enum", TokenEnum},
		{"interface", TokenInterface},
		{"constructor", TokenConstructor},
		{"sequence", TokenSequence},
		{"record", TokenRecord},
	}

	for _, tt := range tests {
		t.Run(tt.keyword, func(t *testing.T) {
			lexer := NewLexer(tt.keyword)
			token := lexer.NextToken()
			if token.Type != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, token.Type)
			}
			if token.Value != tt.keyword {
				t.Errorf("expected value %q, got %q", tt.keyword, token.Value)
			}
		})
	}
}

// TestLexerIdentifiers tests identifier recognition
func TestLexerIdentifiers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
	}{
		{"simple", "foo", "foo"},
		{"with_underscore", "foo_bar", "foo_bar"},
		{"with_numbers", "foo123", "foo123"},
		{"camelCase", "fooBar", "fooBar"},
		{"PascalCase", "FooBar", "FooBar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			token := lexer.NextToken()
			if token.Type != TokenIdent {
				t.Errorf("expected TokenIdent, got %v", token.Type)
			}
			if token.Value != tt.value {
				t.Errorf("expected value %q, got %q", tt.value, token.Value)
			}
		})
	}
}

// TestLexerStrings tests string literal parsing
func TestLexerStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple", `"hello"`, "hello"},
		{"empty", `""`, ""},
		{"with_spaces", `"hello world"`, "hello world"},
		{"escaped_quote", `"say \"hello\""`, `say "hello"`},
		{"escaped_backslash", `"path\\to\\file"`, `path\to\file`},
		{"escaped_newline", `"line1\nline2"`, "line1\nline2"},
		{"escaped_tab", `"col1\tcol2"`, "col1\tcol2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			token := lexer.NextToken()
			if token.Type != TokenString {
				t.Errorf("expected TokenString, got %v", token.Type)
			}
			if token.Value != tt.expected {
				t.Errorf("expected value %q, got %q", tt.expected, token.Value)
			}
		})
	}
}

// TestLexerNumbers tests number parsing
func TestLexerNumbers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
	}{
		{"positive_integer", "123", "123"},
		{"negative_integer", "-456", "-456"},
		{"decimal", "3.14", "3.14"},
		{"negative_decimal", "-2.5", "-2.5"},
		{"zero", "0", "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			token := lexer.NextToken()
			if token.Type != TokenNumber {
				t.Errorf("expected TokenNumber, got %v", token.Type)
			}
			if token.Value != tt.value {
				t.Errorf("expected value %q, got %q", tt.value, token.Value)
			}
		})
	}
}

// TestLexerComments tests comment handling
func TestLexerComments(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []TokenType
	}{
		{
			name:     "single_line_comment",
			input:    "foo // this is a comment\nbar",
			expected: []TokenType{TokenIdent, TokenIdent, TokenEOF},
		},
		{
			name:     "multi_line_comment",
			input:    "foo /* this is a\nmulti-line comment */ bar",
			expected: []TokenType{TokenIdent, TokenIdent, TokenEOF},
		},
		{
			name:     "multiple_comments",
			input:    "// comment 1\nfoo /* comment 2 */ bar // comment 3",
			expected: []TokenType{TokenIdent, TokenIdent, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			for i, expected := range tt.expected {
				token := lexer.NextToken()
				if token.Type != expected {
					t.Errorf("token %d: expected %v, got %v (value: %q)", i, expected, token.Type, token.Value)
				}
			}
		})
	}
}

// TestLexerLineAndColumn tests line and column tracking
func TestLexerLineAndColumn(t *testing.T) {
	input := `namespace foo {
    i64 add(i64 a, i64 b);
}`

	lexer := NewLexer(input)

	// First token: "namespace" at line 1, column 1
	token := lexer.NextToken()
	if token.Line != 1 || token.Column != 1 {
		t.Errorf("expected 1:1, got %d:%d", token.Line, token.Column)
	}

	// Skip to second line
	lexer.NextToken() // foo
	lexer.NextToken() // {

	// "i64" should be on line 2
	token = lexer.NextToken()
	if token.Line != 2 {
		t.Errorf("expected line 2, got %d", token.Line)
	}
}

// TestLexerComplexInput tests lexing a complete UDL snippet
func TestLexerComplexInput(t *testing.T) {
	input := `namespace calculator {
    i64 add(i64 a, i64 b);
    
    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};

[Error]
enum ArithmeticError {
    "DivideByZero",
};`

	lexer := NewLexer(input)
	tokens := []TokenType{}

	for {
		token := lexer.NextToken()
		tokens = append(tokens, token.Type)
		if token.Type == TokenEOF {
			break
		}
	}

	// Verify we got a reasonable number of tokens (not testing exact sequence)
	if len(tokens) < 20 {
		t.Errorf("expected at least 20 tokens, got %d", len(tokens))
	}
}

// TestLexerWhitespace tests whitespace handling
func TestLexerWhitespace(t *testing.T) {
	inputs := []string{
		"foo bar",
		"foo  bar",
		"foo\tbar",
		"foo\n bar",
		"foo \n\t  bar",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			lexer := NewLexer(input)

			token1 := lexer.NextToken()
			if token1.Type != TokenIdent || token1.Value != "foo" {
				t.Errorf("expected foo, got %v: %q", token1.Type, token1.Value)
			}

			token2 := lexer.NextToken()
			if token2.Type != TokenIdent || token2.Value != "bar" {
				t.Errorf("expected bar, got %v: %q", token2.Type, token2.Value)
			}
		})
	}
}
