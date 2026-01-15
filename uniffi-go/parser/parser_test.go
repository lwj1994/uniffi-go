package parser

import (
	"testing"
)

// TestParserNamespace tests namespace parsing
func TestParserNamespace(t *testing.T) {
	input := `namespace calculator {
    i64 add(i64 a, i64 b);
    void initialize();
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if schema.Namespace != "calculator" {
		t.Errorf("expected namespace 'calculator', got %q", schema.Namespace)
	}

	if len(schema.Functions) != 2 {
		t.Fatalf("expected 2 functions, got %d", len(schema.Functions))
	}

	// Check first function
	fn := schema.Functions[0]
	if fn.Name != "add" {
		t.Errorf("expected function name 'add', got %q", fn.Name)
	}
	if fn.ReturnType.Name != "i64" {
		t.Errorf("expected return type 'i64', got %q", fn.ReturnType.Name)
	}
	if len(fn.Arguments) != 2 {
		t.Fatalf("expected 2 arguments, got %d", len(fn.Arguments))
	}

	// Check second function
	fn2 := schema.Functions[1]
	if fn2.Name != "initialize" {
		t.Errorf("expected function name 'initialize', got %q", fn2.Name)
	}
	if fn2.ReturnType.Name != "void" {
		t.Errorf("expected return type 'void', got %q", fn2.ReturnType.Name)
	}
}

// TestParserFunctionWithThrows tests function with error handling
func TestParserFunctionWithThrows(t *testing.T) {
	input := `namespace math {
    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};

[Error]
enum ArithmeticError {
    "DivideByZero",
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(schema.Functions) != 1 {
		t.Fatalf("expected 1 function, got %d", len(schema.Functions))
	}

	fn := schema.Functions[0]
	if fn.Throws != "ArithmeticError" {
		t.Errorf("expected throws 'ArithmeticError', got %q", fn.Throws)
	}

	if len(schema.Errors) != 1 {
		t.Fatalf("expected 1 error type, got %d", len(schema.Errors))
	}

	errorType := schema.Errors[0]
	if errorType.Name != "ArithmeticError" {
		t.Errorf("expected error name 'ArithmeticError', got %q", errorType.Name)
	}
}

// TestParserDictionary tests dictionary parsing
func TestParserDictionary(t *testing.T) {
	input := `namespace app {};

dictionary User {
    i64 id;
    string name;
    string? email;
    i32 age;
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(schema.Dictionaries) != 1 {
		t.Fatalf("expected 1 dictionary, got %d", len(schema.Dictionaries))
	}

	dict := schema.Dictionaries[0]
	if dict.Name != "User" {
		t.Errorf("expected dictionary name 'User', got %q", dict.Name)
	}

	if len(dict.Fields) != 4 {
		t.Fatalf("expected 4 fields, got %d", len(dict.Fields))
	}

	// Check optional field
	emailField := dict.Fields[2]
	if emailField.Name != "email" {
		t.Errorf("expected field name 'email', got %q", emailField.Name)
	}
	if !emailField.Type.Optional {
		t.Error("expected email field to be optional")
	}
	if emailField.Type.Name != "string" {
		t.Errorf("expected field type 'string', got %q", emailField.Type.Name)
	}
}

// TestParserEnum tests enum parsing
func TestParserEnum(t *testing.T) {
	input := `namespace app {};

enum Status {
    "Pending",
    "Active",
    "Completed",
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(schema.Enums) != 1 {
		t.Fatalf("expected 1 enum, got %d", len(schema.Enums))
	}

	enum := schema.Enums[0]
	if enum.Name != "Status" {
		t.Errorf("expected enum name 'Status', got %q", enum.Name)
	}

	if len(enum.Variants) != 3 {
		t.Fatalf("expected 3 variants, got %d", len(enum.Variants))
	}

	expectedVariants := []string{"Pending", "Active", "Completed"}
	for i, expected := range expectedVariants {
		if enum.Variants[i].Name != expected {
			t.Errorf("variant %d: expected %q, got %q", i, expected, enum.Variants[i].Name)
		}
	}
}

// TestParserInterface tests interface parsing
func TestParserInterface(t *testing.T) {
	input := `namespace app {};

interface Calculator {
    constructor(string name);
    
    i64 add(i64 a, i64 b);
    i64 subtract(i64 a, i64 b);
    
    [Throws=ArithmeticError]
    i64 divide(i64 a, i64 b);
};

[Error]
enum ArithmeticError {
    "DivideByZero",
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(schema.Interfaces) != 1 {
		t.Fatalf("expected 1 interface, got %d", len(schema.Interfaces))
	}

	iface := schema.Interfaces[0]
	if iface.Name != "Calculator" {
		t.Errorf("expected interface name 'Calculator', got %q", iface.Name)
	}

	// Check constructor
	if iface.Constructor == nil {
		t.Fatal("expected constructor, got nil")
	}
	if len(iface.Constructor.Arguments) != 1 {
		t.Fatalf("expected 1 constructor argument, got %d", len(iface.Constructor.Arguments))
	}

	// Check methods
	if len(iface.Methods) != 3 {
		t.Fatalf("expected 3 methods, got %d", len(iface.Methods))
	}

	// Check method with throws
	divideMethod := iface.Methods[2]
	if divideMethod.Name != "divide" {
		t.Errorf("expected method name 'divide', got %q", divideMethod.Name)
	}
	if divideMethod.Throws != "ArithmeticError" {
		t.Errorf("expected throws 'ArithmeticError', got %q", divideMethod.Throws)
	}
}

// TestParserCallbackInterface tests callback interface parsing
func TestParserCallbackInterface(t *testing.T) {
	input := `namespace logger {
    void set_logger(LoggerCallback logger);
};

[Callback]
interface LoggerCallback {
    void on_log(string message, i64 timestamp);
    boolean on_error(string error);
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(schema.Interfaces) != 1 {
		t.Fatalf("expected 1 interface, got %d", len(schema.Interfaces))
	}

	iface := schema.Interfaces[0]
	if iface.Name != "LoggerCallback" {
		t.Errorf("expected interface name 'LoggerCallback', got %q", iface.Name)
	}

	if !iface.IsCallback {
		t.Error("expected interface to be marked as callback")
	}

	if len(iface.Methods) != 2 {
		t.Fatalf("expected 2 methods, got %d", len(iface.Methods))
	}
}

// TestParserSequenceType tests sequence type parsing
func TestParserSequenceType(t *testing.T) {
	input := `namespace app {
    sequence<string> get_tags();
    void set_tags(sequence<string> tags);
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	fn := schema.Functions[0]
	if !fn.ReturnType.Sequence {
		t.Error("expected return type to be sequence")
	}
	if fn.ReturnType.Inner == nil {
		t.Fatal("expected inner type, got nil")
	}
	if fn.ReturnType.Inner.Name != "string" {
		t.Errorf("expected inner type 'string', got %q", fn.ReturnType.Inner.Name)
	}
}

// TestParserRecordType tests record (map) type parsing
func TestParserRecordType(t *testing.T) {
	input := `namespace app {
    record<string, i64> get_scores();
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	fn := schema.Functions[0]
	if !fn.ReturnType.Map {
		t.Error("expected return type to be map")
	}
	if fn.ReturnType.KeyType == nil {
		t.Fatal("expected key type, got nil")
	}
	if fn.ReturnType.KeyType.Name != "string" {
		t.Errorf("expected key type 'string', got %q", fn.ReturnType.KeyType.Name)
	}
	if fn.ReturnType.Inner == nil {
		t.Fatal("expected value type, got nil")
	}
	if fn.ReturnType.Inner.Name != "i64" {
		t.Errorf("expected value type 'i64', got %q", fn.ReturnType.Inner.Name)
	}
}

// TestParserOptionalTypes tests optional type parsing
func TestParserOptionalTypes(t *testing.T) {
	input := `namespace app {
    string? get_name(i64 id);
    void update(string? nickname);
    sequence<string?> get_nullable_list();
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	// Test optional return type
	fn1 := schema.Functions[0]
	if !fn1.ReturnType.Optional {
		t.Error("expected return type to be optional")
	}
	if fn1.ReturnType.Name != "string" {
		t.Errorf("expected type 'string', got %q", fn1.ReturnType.Name)
	}

	// Test optional parameter
	fn2 := schema.Functions[1]
	if !fn2.Arguments[0].Type.Optional {
		t.Error("expected argument type to be optional")
	}

	// Test sequence of optional
	fn3 := schema.Functions[2]
	if !fn3.ReturnType.Sequence {
		t.Error("expected sequence type")
	}
	if fn3.ReturnType.Inner == nil {
		t.Fatal("expected inner type, got nil")
	}
	if !fn3.ReturnType.Inner.Optional {
		t.Error("expected inner type to be optional")
	}
}

// TestParserPrimitiveTypes tests all primitive type parsing
func TestParserPrimitiveTypes(t *testing.T) {
	primitives := []string{
		"i8", "i16", "i32", "i64",
		"u8", "u16", "u32", "u64",
		"f32", "f64",
		"boolean", "string", "bytes", "void",
	}

	for _, prim := range primitives {
		t.Run(prim, func(t *testing.T) {
			input := "namespace app { " + prim + " test(); };"

			parser := NewParser(input)
			schema, err := parser.Parse()

			if err != nil {
				t.Fatalf("parse error: %v", err)
			}

			if len(schema.Functions) != 1 {
				t.Fatalf("expected 1 function, got %d", len(schema.Functions))
			}

			fn := schema.Functions[0]
			if fn.ReturnType.Name != prim {
				t.Errorf("expected type %q, got %q", prim, fn.ReturnType.Name)
			}
		})
	}
}

// TestParserComplexSchema tests a complex UDL schema
func TestParserComplexSchema(t *testing.T) {
	input := `namespace todo_app {
    void init(string db_path);
    sequence<Todo> get_all_todos();
    
    [Throws=TodoError]
    void delete_todo(i64 id);
};

dictionary Todo {
    i64 id;
    string title;
    string? description;
    Status status;
};

enum Status {
    "Pending",
    "Completed",
};

[Error]
enum TodoError {
    "NotFound",
    "DatabaseError",
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	// Verify schema structure
	if schema.Namespace != "todo_app" {
		t.Errorf("expected namespace 'todo_app', got %q", schema.Namespace)
	}

	if len(schema.Functions) != 3 {
		t.Errorf("expected 3 functions, got %d", len(schema.Functions))
	}

	if len(schema.Dictionaries) != 1 {
		t.Errorf("expected 1 dictionary, got %d", len(schema.Dictionaries))
	}

	if len(schema.Enums) != 1 {
		t.Errorf("expected 1 enum, got %d", len(schema.Enums))
	}

	if len(schema.Errors) != 1 {
		t.Errorf("expected 1 error type, got %d", len(schema.Errors))
	}
}

// TestParserErrorHandling tests error reporting
func TestParserErrorHandling(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "missing_namespace",
			input: "i64 add(i64 a, i64 b);",
		},
		{
			name:  "missing_semicolon",
			input: "namespace app { void test() }",
		},
		{
			name:  "invalid_type",
			input: "namespace app { test(); };",
		},
		{
			name:  "unclosed_brace",
			input: "namespace app { void test();",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser(tt.input)
			_, err := parser.Parse()

			if err == nil {
				t.Error("expected parse error, got nil")
			}
		})
	}
}

// TestParserEmptyNamespace tests empty namespace
func TestParserEmptyNamespace(t *testing.T) {
	input := "namespace empty {};"

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if schema.Namespace != "empty" {
		t.Errorf("expected namespace 'empty', got %q", schema.Namespace)
	}

	if len(schema.Functions) != 0 {
		t.Errorf("expected 0 functions, got %d", len(schema.Functions))
	}
}

// TestParserNestedTypes tests nested complex types
func TestParserNestedTypes(t *testing.T) {
	input := `namespace app {
    sequence<record<string, i64>> get_data();
    record<string, sequence<i32>> get_grouped();
};`

	parser := NewParser(input)
	schema, err := parser.Parse()

	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	// Test sequence of record
	fn1 := schema.Functions[0]
	if !fn1.ReturnType.Sequence {
		t.Error("expected sequence type")
	}
	if fn1.ReturnType.Inner == nil {
		t.Fatal("expected inner type")
	}
	if !fn1.ReturnType.Inner.Map {
		t.Error("expected inner type to be map")
	}

	// Test record of sequence
	fn2 := schema.Functions[1]
	if !fn2.ReturnType.Map {
		t.Error("expected map type")
	}
	if fn2.ReturnType.Inner == nil {
		t.Fatal("expected value type")
	}
	if !fn2.ReturnType.Inner.Sequence {
		t.Error("expected value type to be sequence")
	}
}
