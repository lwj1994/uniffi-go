// Package parser implements a UDL file parser.
package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType represents the type of a lexical token.
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenString
	TokenNumber
	TokenLBrace    // {
	TokenRBrace    // }
	TokenLParen    // (
	TokenRParen    // )
	TokenLBracket  // [
	TokenRBracket  // ]
	TokenLAngle    // <
	TokenRAngle    // >
	TokenSemicolon // ;
	TokenColon     // :
	TokenComma     // ,
	TokenQuestion  // ?
	TokenEquals    // =

	// Keywords
	TokenNamespace
	TokenDictionary
	TokenEnum
	TokenInterface
	TokenConstructor
	TokenSequence
	TokenRecord
)

var keywords = map[string]TokenType{
	"namespace":   TokenNamespace,
	"dictionary":  TokenDictionary,
	"enum":        TokenEnum,
	"interface":   TokenInterface,
	"constructor": TokenConstructor,
	"sequence":    TokenSequence,
	"record":      TokenRecord,
}

// Token represents a lexical token.
type Token struct {
	Type    TokenType
	Value   string
	Line    int
	Column  int
}

// Lexer tokenizes UDL input.
type Lexer struct {
	input   string
	pos     int
	line    int
	column  int
}

// NewLexer creates a new lexer for the given input.
func NewLexer(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// NextToken returns the next token from the input.
func (l *Lexer) NextToken() Token {
	l.skipWhitespaceAndComments()

	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF, Line: l.line, Column: l.column}
	}

	ch := l.input[l.pos]
	startLine := l.line
	startColumn := l.column

	// Single character tokens
	switch ch {
	case '{':
		l.advance()
		return Token{Type: TokenLBrace, Value: "{", Line: startLine, Column: startColumn}
	case '}':
		l.advance()
		return Token{Type: TokenRBrace, Value: "}", Line: startLine, Column: startColumn}
	case '(':
		l.advance()
		return Token{Type: TokenLParen, Value: "(", Line: startLine, Column: startColumn}
	case ')':
		l.advance()
		return Token{Type: TokenRParen, Value: ")", Line: startLine, Column: startColumn}
	case '[':
		l.advance()
		return Token{Type: TokenLBracket, Value: "[", Line: startLine, Column: startColumn}
	case ']':
		l.advance()
		return Token{Type: TokenRBracket, Value: "]", Line: startLine, Column: startColumn}
	case '<':
		l.advance()
		return Token{Type: TokenLAngle, Value: "<", Line: startLine, Column: startColumn}
	case '>':
		l.advance()
		return Token{Type: TokenRAngle, Value: ">", Line: startLine, Column: startColumn}
	case ';':
		l.advance()
		return Token{Type: TokenSemicolon, Value: ";", Line: startLine, Column: startColumn}
	case ':':
		l.advance()
		return Token{Type: TokenColon, Value: ":", Line: startLine, Column: startColumn}
	case ',':
		l.advance()
		return Token{Type: TokenComma, Value: ",", Line: startLine, Column: startColumn}
	case '?':
		l.advance()
		return Token{Type: TokenQuestion, Value: "?", Line: startLine, Column: startColumn}
	case '=':
		l.advance()
		return Token{Type: TokenEquals, Value: "=", Line: startLine, Column: startColumn}
	case '"':
		return l.readString()
	}

	// Identifiers and keywords
	if unicode.IsLetter(rune(ch)) || ch == '_' {
		return l.readIdentifier()
	}

	// Numbers
	if unicode.IsDigit(rune(ch)) || ch == '-' {
		return l.readNumber()
	}

	// Unknown character
	l.advance()
	return Token{Type: TokenEOF, Value: string(ch), Line: startLine, Column: startColumn}
}

func (l *Lexer) advance() {
	if l.pos < len(l.input) {
		if l.input[l.pos] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.pos++
	}
}

func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		// Skip whitespace
		if unicode.IsSpace(rune(ch)) {
			l.advance()
			continue
		}

		// Skip single-line comments
		if ch == '/' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '/' {
			for l.pos < len(l.input) && l.input[l.pos] != '\n' {
				l.advance()
			}
			continue
		}

		// Skip multi-line comments
		if ch == '/' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '*' {
			l.advance() // skip /
			l.advance() // skip *
			for l.pos+1 < len(l.input) {
				if l.input[l.pos] == '*' && l.input[l.pos+1] == '/' {
					l.advance() // skip *
					l.advance() // skip /
					break
				}
				l.advance()
			}
			continue
		}

		break
	}
}

func (l *Lexer) readIdentifier() Token {
	startLine := l.line
	startColumn := l.column
	start := l.pos

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' {
			l.advance()
		} else {
			break
		}
	}

	value := l.input[start:l.pos]

	// Check if it's a keyword
	if tokenType, ok := keywords[value]; ok {
		return Token{Type: tokenType, Value: value, Line: startLine, Column: startColumn}
	}

	return Token{Type: TokenIdent, Value: value, Line: startLine, Column: startColumn}
}

func (l *Lexer) readString() Token {
	startLine := l.line
	startColumn := l.column
	l.advance() // skip opening quote

	var sb strings.Builder
	for l.pos < len(l.input) && l.input[l.pos] != '"' {
		if l.input[l.pos] == '\\' && l.pos+1 < len(l.input) {
			l.advance()
			switch l.input[l.pos] {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			default:
				sb.WriteByte(l.input[l.pos])
			}
		} else {
			sb.WriteByte(l.input[l.pos])
		}
		l.advance()
	}

	if l.pos < len(l.input) {
		l.advance() // skip closing quote
	}

	return Token{Type: TokenString, Value: sb.String(), Line: startLine, Column: startColumn}
}

func (l *Lexer) readNumber() Token {
	startLine := l.line
	startColumn := l.column
	start := l.pos

	if l.input[l.pos] == '-' {
		l.advance()
	}

	for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
		l.advance()
	}

	// Handle decimal
	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		l.advance()
		for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
			l.advance()
		}
	}

	return Token{Type: TokenNumber, Value: l.input[start:l.pos], Line: startLine, Column: startColumn}
}

func (t Token) String() string {
	return fmt.Sprintf("Token{%v, %q, %d:%d}", t.Type, t.Value, t.Line, t.Column)
}
