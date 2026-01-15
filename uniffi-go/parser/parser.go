package parser

import (
	"fmt"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
)

// Parser parses UDL tokens into an AST.
type Parser struct {
	lexer   *Lexer
	current Token
	peek    Token
}

// NewParser creates a new parser for the given input.
func NewParser(input string) *Parser {
	p := &Parser{
		lexer: NewLexer(input),
	}
	// Read two tokens to initialize current and peek
	p.current = p.lexer.NextToken()
	p.peek = p.lexer.NextToken()
	return p
}

// Parse parses the entire UDL file and returns the schema.
func (p *Parser) Parse() (*ast.Schema, error) {
	schema := &ast.Schema{}

	for p.current.Type != TokenEOF {
		// Check for attributes like [Error]
		var attributes []string
		for p.current.Type == TokenLBracket {
			attr, err := p.parseAttribute()
			if err != nil {
				return nil, err
			}
			attributes = append(attributes, attr)
		}

		switch p.current.Type {
		case TokenNamespace:
			ns, funcs, err := p.parseNamespace()
			if err != nil {
				return nil, err
			}
			schema.Namespace = ns
			schema.Functions = append(schema.Functions, funcs...)

		case TokenDictionary:
			dict, err := p.parseDictionary()
			if err != nil {
				return nil, err
			}
			schema.Dictionaries = append(schema.Dictionaries, dict)

		case TokenEnum:
			enum, err := p.parseEnum()
			if err != nil {
				return nil, err
			}
			// Check if it's an error enum
			if containsAttribute(attributes, "Error") {
				schema.Errors = append(schema.Errors, &ast.Error{
					Name:     enum.Name,
					Variants: enum.Variants,
				})
			} else {
				schema.Enums = append(schema.Enums, enum)
			}

		case TokenInterface:
			iface, err := p.parseInterface()
			if err != nil {
				return nil, err
			}
			// Check if it's a callback interface
			if containsAttribute(attributes, "Callback") {
				iface.IsCallback = true
			}
			schema.Interfaces = append(schema.Interfaces, iface)

		default:
			return nil, p.errorf("unexpected token: %v", p.current)
		}
	}

	return schema, nil
}

func (p *Parser) advance() {
	p.current = p.peek
	p.peek = p.lexer.NextToken()
}

func (p *Parser) expect(t TokenType) error {
	if p.current.Type != t {
		return p.errorf("expected %v, got %v", t, p.current.Type)
	}
	p.advance()
	return nil
}

func (p *Parser) errorf(format string, args ...interface{}) error {
	return fmt.Errorf("parse error at %d:%d: %s", p.current.Line, p.current.Column, fmt.Sprintf(format, args...))
}

func (p *Parser) parseAttribute() (string, error) {
	if err := p.expect(TokenLBracket); err != nil {
		return "", err
	}

	if p.current.Type != TokenIdent {
		return "", p.errorf("expected attribute name")
	}
	name := p.current.Value
	p.advance()

	// Handle attribute with value like [Throws=ErrorType]
	if p.current.Type == TokenEquals {
		p.advance()
		if p.current.Type == TokenIdent {
			name = name + "=" + p.current.Value
			p.advance()
		}
	}

	if err := p.expect(TokenRBracket); err != nil {
		return "", err
	}

	return name, nil
}

func (p *Parser) parseNamespace() (string, []*ast.Function, error) {
	if err := p.expect(TokenNamespace); err != nil {
		return "", nil, err
	}

	if p.current.Type != TokenIdent {
		return "", nil, p.errorf("expected namespace name")
	}
	name := p.current.Value
	p.advance()

	if err := p.expect(TokenLBrace); err != nil {
		return "", nil, err
	}

	var functions []*ast.Function
	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		// Check for attributes
		var throws string
		for p.current.Type == TokenLBracket {
			attr, err := p.parseAttribute()
			if err != nil {
				return "", nil, err
			}
			if len(attr) > 7 && attr[:7] == "Throws=" {
				throws = attr[7:]
			}
		}

		fn, err := p.parseFunction()
		if err != nil {
			return "", nil, err
		}
		fn.Throws = throws
		functions = append(functions, fn)
	}

	if err := p.expect(TokenRBrace); err != nil {
		return "", nil, err
	}

	// Optional semicolon after namespace
	if p.current.Type == TokenSemicolon {
		p.advance()
	}

	return name, functions, nil
}

func (p *Parser) parseFunction() (*ast.Function, error) {
	fn := &ast.Function{}

	// Parse return type
	retType, err := p.parseType()
	if err != nil {
		return nil, err
	}
	fn.ReturnType = retType

	// Parse function name
	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected function name")
	}
	fn.Name = p.current.Value
	p.advance()

	// Parse arguments
	if err := p.expect(TokenLParen); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRParen && p.current.Type != TokenEOF {
		arg, err := p.parseArgument()
		if err != nil {
			return nil, err
		}
		fn.Arguments = append(fn.Arguments, arg)

		if p.current.Type == TokenComma {
			p.advance()
		}
	}

	if err := p.expect(TokenRParen); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return fn, nil
}

func (p *Parser) parseArgument() (*ast.Argument, error) {
	// Skip [ByRef] attribute if present
	if p.current.Type == TokenLBracket {
		for p.current.Type != TokenRBracket && p.current.Type != TokenEOF {
			p.advance()
		}
		p.advance() // skip ]
	}

	// Parse type
	argType, err := p.parseType()
	if err != nil {
		return nil, err
	}

	// Parse name
	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected argument name")
	}
	name := p.current.Value
	p.advance()

	return &ast.Argument{Name: name, Type: argType}, nil
}

func (p *Parser) parseType() (ast.Type, error) {
	t := ast.Type{}

	// Handle sequence<T>
	if p.current.Type == TokenSequence {
		p.advance()
		if err := p.expect(TokenLAngle); err != nil {
			return t, err
		}
		inner, err := p.parseType()
		if err != nil {
			return t, err
		}
		if err := p.expect(TokenRAngle); err != nil {
			return t, err
		}
		t.Sequence = true
		t.Inner = &inner
		t.Name = "sequence"

		// Check for optional
		if p.current.Type == TokenQuestion {
			p.advance()
			t.Optional = true
		}
		return t, nil
	}

	// Handle record<K, V>
	if p.current.Type == TokenRecord {
		p.advance()
		if err := p.expect(TokenLAngle); err != nil {
			return t, err
		}
		keyType, err := p.parseType()
		if err != nil {
			return t, err
		}
		if err := p.expect(TokenComma); err != nil {
			return t, err
		}
		valueType, err := p.parseType()
		if err != nil {
			return t, err
		}
		if err := p.expect(TokenRAngle); err != nil {
			return t, err
		}
		t.Map = true
		t.KeyType = &keyType
		t.Inner = &valueType
		t.Name = "record"
		return t, nil
	}

	// Basic type name
	if p.current.Type != TokenIdent {
		return t, p.errorf("expected type name, got %v", p.current)
	}
	t.Name = p.current.Value
	p.advance()

	// Check for optional (?)
	if p.current.Type == TokenQuestion {
		p.advance()
		t.Optional = true
	}

	return t, nil
}

func (p *Parser) parseDictionary() (*ast.Dictionary, error) {
	if err := p.expect(TokenDictionary); err != nil {
		return nil, err
	}

	dict := &ast.Dictionary{}

	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected dictionary name")
	}
	dict.Name = p.current.Value
	p.advance()

	if err := p.expect(TokenLBrace); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		field, err := p.parseField()
		if err != nil {
			return nil, err
		}
		dict.Fields = append(dict.Fields, field)
	}

	if err := p.expect(TokenRBrace); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return dict, nil
}

func (p *Parser) parseField() (*ast.Field, error) {
	// Parse type
	fieldType, err := p.parseType()
	if err != nil {
		return nil, err
	}

	// Parse name
	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected field name")
	}
	name := p.current.Value
	p.advance()

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return &ast.Field{Name: name, Type: fieldType}, nil
}

func (p *Parser) parseEnum() (*ast.Enum, error) {
	if err := p.expect(TokenEnum); err != nil {
		return nil, err
	}

	enum := &ast.Enum{}

	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected enum name")
	}
	enum.Name = p.current.Value
	p.advance()

	if err := p.expect(TokenLBrace); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		// Enum variants can be strings like "Variant" or identifiers
		var variantName string
		if p.current.Type == TokenString {
			variantName = p.current.Value
			p.advance()
		} else if p.current.Type == TokenIdent {
			variantName = p.current.Value
			p.advance()
		} else {
			return nil, p.errorf("expected enum variant")
		}

		enum.Variants = append(enum.Variants, &ast.EnumVariant{Name: variantName})

		if p.current.Type == TokenComma {
			p.advance()
		}
	}

	if err := p.expect(TokenRBrace); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return enum, nil
}

func (p *Parser) parseInterface() (*ast.Interface, error) {
	if err := p.expect(TokenInterface); err != nil {
		return nil, err
	}

	iface := &ast.Interface{}

	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected interface name")
	}
	iface.Name = p.current.Value
	p.advance()

	if err := p.expect(TokenLBrace); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRBrace && p.current.Type != TokenEOF {
		// Check for attributes
		var throws string
		for p.current.Type == TokenLBracket {
			attr, err := p.parseAttribute()
			if err != nil {
				return nil, err
			}
			if len(attr) > 7 && attr[:7] == "Throws=" {
				throws = attr[7:]
			}
		}

		// Check if it's a constructor
		if p.current.Type == TokenConstructor {
			ctor, err := p.parseConstructor()
			if err != nil {
				return nil, err
			}
			iface.Constructor = ctor
		} else {
			method, err := p.parseMethod()
			if err != nil {
				return nil, err
			}
			method.Throws = throws
			iface.Methods = append(iface.Methods, method)
		}
	}

	if err := p.expect(TokenRBrace); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return iface, nil
}

func (p *Parser) parseConstructor() (*ast.Constructor, error) {
	if err := p.expect(TokenConstructor); err != nil {
		return nil, err
	}

	ctor := &ast.Constructor{}

	if err := p.expect(TokenLParen); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRParen && p.current.Type != TokenEOF {
		arg, err := p.parseArgument()
		if err != nil {
			return nil, err
		}
		ctor.Arguments = append(ctor.Arguments, arg)

		if p.current.Type == TokenComma {
			p.advance()
		}
	}

	if err := p.expect(TokenRParen); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return ctor, nil
}

func (p *Parser) parseMethod() (*ast.Method, error) {
	method := &ast.Method{}

	// Parse return type
	retType, err := p.parseType()
	if err != nil {
		return nil, err
	}
	method.ReturnType = retType

	// Parse method name
	if p.current.Type != TokenIdent {
		return nil, p.errorf("expected method name")
	}
	method.Name = p.current.Value
	p.advance()

	// Parse arguments
	if err := p.expect(TokenLParen); err != nil {
		return nil, err
	}

	for p.current.Type != TokenRParen && p.current.Type != TokenEOF {
		arg, err := p.parseArgument()
		if err != nil {
			return nil, err
		}
		method.Arguments = append(method.Arguments, arg)

		if p.current.Type == TokenComma {
			p.advance()
		}
	}

	if err := p.expect(TokenRParen); err != nil {
		return nil, err
	}

	if err := p.expect(TokenSemicolon); err != nil {
		return nil, err
	}

	return method, nil
}

func containsAttribute(attrs []string, name string) bool {
	for _, attr := range attrs {
		if attr == name {
			return true
		}
	}
	return false
}
