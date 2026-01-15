package golang

import (
	"strings"
	"testing"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
)

// TestGeneratorBasicNamespace tests generating code for a basic namespace
func TestGeneratorBasicNamespace(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "calculator",
		Functions: []*ast.Function{
			{
				Name:       "add",
				ReturnType: ast.Type{Name: ast.TypeI64},
				Arguments: []*ast.Argument{
					{Name: "a", Type: ast.Type{Name: ast.TypeI64}},
					{Name: "b", Type: ast.Type{Name: ast.TypeI64}},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify package declaration
	if !strings.Contains(code, "package calculator") {
		t.Error("expected package declaration")
	}

	// Verify function export
	if !strings.Contains(code, "uniffi_calculator_fn_add") {
		t.Error("expected exported function")
	}

	// Verify implementation stub
	if !strings.Contains(code, "implAdd") {
		t.Error("expected implementation stub")
	}
}

// TestGoType tests Go type conversion
func TestGoType(t *testing.T) {
	tests := []struct {
		name     string
		input    ast.Type
		expected string
	}{
		// Primitive types
		{"i64", ast.Type{Name: ast.TypeI64}, "int64"},
		{"i32", ast.Type{Name: ast.TypeI32}, "int32"},
		{"i16", ast.Type{Name: ast.TypeI16}, "int16"},
		{"i8", ast.Type{Name: ast.TypeI8}, "int8"},
		{"u64", ast.Type{Name: ast.TypeU64}, "uint64"},
		{"u32", ast.Type{Name: ast.TypeU32}, "uint32"},
		{"u16", ast.Type{Name: ast.TypeU16}, "uint16"},
		{"u8", ast.Type{Name: ast.TypeU8}, "uint8"},
		{"f64", ast.Type{Name: ast.TypeF64}, "float64"},
		{"f32", ast.Type{Name: ast.TypeF32}, "float32"},
		{"boolean", ast.Type{Name: ast.TypeBool}, "bool"},
		{"string", ast.Type{Name: ast.TypeString}, "string"},
		{"bytes", ast.Type{Name: ast.TypeBytes}, "[]byte"},
		{"void", ast.Type{Name: ast.TypeVoid}, ""},

		// Optional types
		{"optional_string", ast.Type{Name: ast.TypeString, Optional: true}, "*string"},
		{"optional_i64", ast.Type{Name: ast.TypeI64, Optional: true}, "*int64"},

		// Sequence types
		{
			"sequence_string",
			ast.Type{
				Name:     "sequence",
				Sequence: true,
				Inner:    &ast.Type{Name: ast.TypeString},
			},
			"[]string",
		},
		{
			"sequence_i64",
			ast.Type{
				Name:     "sequence",
				Sequence: true,
				Inner:    &ast.Type{Name: ast.TypeI64},
			},
			"[]int64",
		},

		// Map types
		{
			"record_string_i64",
			ast.Type{
				Name:    "record",
				Map:     true,
				KeyType: &ast.Type{Name: ast.TypeString},
				Inner:   &ast.Type{Name: ast.TypeI64},
			},
			"map[string]int64",
		},

		// Custom types
		{"custom", ast.Type{Name: "User"}, "User"},
	}

	gen := New(&ast.Schema{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.goType(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestCgoType tests CGO type conversion
func TestCgoType(t *testing.T) {
	tests := []struct {
		name     string
		input    ast.Type
		expected string
	}{
		{"i64", ast.Type{Name: ast.TypeI64}, "C.int64_t"},
		{"i32", ast.Type{Name: ast.TypeI32}, "C.int32_t"},
		{"u64", ast.Type{Name: ast.TypeU64}, "C.uint64_t"},
		{"u32", ast.Type{Name: ast.TypeU32}, "C.uint32_t"},
		{"f64", ast.Type{Name: ast.TypeF64}, "C.double"},
		{"f32", ast.Type{Name: ast.TypeF32}, "C.float"},
		{"boolean", ast.Type{Name: ast.TypeBool}, "C.int8_t"},
		{"string", ast.Type{Name: ast.TypeString}, "*C.char"},
		{"bytes", ast.Type{Name: ast.TypeBytes}, "C.FfiBuffer"},
		{"void", ast.Type{Name: ast.TypeVoid}, ""},

		// Optional/complex types use FfiBuffer
		{"optional", ast.Type{Name: ast.TypeString, Optional: true}, "C.FfiBuffer"},
		{
			"sequence",
			ast.Type{
				Name:     "sequence",
				Sequence: true,
				Inner:    &ast.Type{Name: ast.TypeString},
			},
			"C.FfiBuffer",
		},
	}

	gen := New(&ast.Schema{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.cgoType(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestPascalCase tests PascalCase conversion
func TestPascalCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"hello_world", "HelloWorld"},
		{"helloWorld", "HelloWorld"},
		{"HELLO_WORLD", "HelloWorld"},
		{"my_var_name", "MyVarName"},
		{"", ""},
		{"a", "A"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := pascalCase(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestCamelCase tests camelCase conversion
func TestCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"Hello", "hello"},
		{"hello_world", "helloWorld"},
		{"HelloWorld", "helloWorld"},
		{"HELLO_WORLD", "helloWorld"},
		{"my_var_name", "myVarName"},
		{"", ""},
		{"A", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := camelCase(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestSnakeCase tests snake_case conversion
func TestSnakeCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"Hello", "hello"},
		{"HelloWorld", "hello_world"},
		{"helloWorld", "hello_world"},
		{"hello_world", "hello_world"},
		{"HELLO_WORLD", "hello_world"},
		{"MyVarName", "my_var_name"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := snakeCase(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestGeneratorWithError tests generating code with error handling
func TestGeneratorWithError(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "math",
		Functions: []*ast.Function{
			{
				Name:       "divide",
				ReturnType: ast.Type{Name: ast.TypeI64},
				Arguments: []*ast.Argument{
					{Name: "a", Type: ast.Type{Name: ast.TypeI64}},
					{Name: "b", Type: ast.Type{Name: ast.TypeI64}},
				},
				Throws: "ArithmeticError",
			},
		},
		Errors: []*ast.Error{
			{
				Name: "ArithmeticError",
				Variants: []*ast.EnumVariant{
					{Name: "DivideByZero"},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify error type generation
	if !strings.Contains(code, "type ArithmeticError") {
		t.Error("expected error type definition")
	}

	// Verify FFI result handling
	if !strings.Contains(code, "C.FfiResult") {
		t.Error("expected FfiResult for throwing functions")
	}
}

// TestGeneratorWithDictionary tests generating code with dictionary
func TestGeneratorWithDictionary(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "app",
		Dictionaries: []*ast.Dictionary{
			{
				Name: "User",
				Fields: []*ast.Field{
					{Name: "id", Type: ast.Type{Name: ast.TypeI64}},
					{Name: "name", Type: ast.Type{Name: ast.TypeString}},
					{Name: "email", Type: ast.Type{Name: ast.TypeString, Optional: true}},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify struct definition
	if !strings.Contains(code, "type User struct") {
		t.Error("expected struct definition")
	}

	// Verify fields
	if !strings.Contains(code, "Id int64") {
		t.Error("expected Id field")
	}

	if !strings.Contains(code, "Name string") {
		t.Error("expected Name field")
	}

	if !strings.Contains(code, "Email *string") {
		t.Error("expected optional Email field")
	}
}

// TestGeneratorWithEnum tests generating code with enum
func TestGeneratorWithEnum(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "app",
		Enums: []*ast.Enum{
			{
				Name: "Status",
				Variants: []*ast.EnumVariant{
					{Name: "Pending"},
					{Name: "Active"},
					{Name: "Completed"},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify enum type
	if !strings.Contains(code, "type Status int") {
		t.Error("expected enum type definition")
	}

	// Verify variants
	if !strings.Contains(code, "StatusPending") {
		t.Error("expected Pending variant")
	}

	if !strings.Contains(code, "StatusActive") {
		t.Error("expected Active variant")
	}

	if !strings.Contains(code, "StatusCompleted") {
		t.Error("expected Completed variant")
	}
}

// TestGeneratorWithInterface tests generating code with interface
func TestGeneratorWithInterface(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "app",
		Interfaces: []*ast.Interface{
			{
				Name: "Calculator",
				Constructor: &ast.Constructor{
					Arguments: []*ast.Argument{
						{Name: "name", Type: ast.Type{Name: ast.TypeString}},
					},
				},
				Methods: []*ast.Method{
					{
						Name:       "add",
						ReturnType: ast.Type{Name: ast.TypeI64},
						Arguments: []*ast.Argument{
							{Name: "a", Type: ast.Type{Name: ast.TypeI64}},
							{Name: "b", Type: ast.Type{Name: ast.TypeI64}},
						},
					},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify interface definition
	if !strings.Contains(code, "type Calculator interface") {
		t.Error("expected interface definition")
	}

	// Verify method signature
	if !strings.Contains(code, "Add(a int64, b int64) int64") {
		t.Error("expected Add method")
	}
}

// TestGeneratorWithCallbackInterface tests generating code with callback interface
func TestGeneratorWithCallbackInterface(t *testing.T) {
	schema := &ast.Schema{
		Namespace: "logger",
		Functions: []*ast.Function{
			{
				Name:       "set_logger",
				ReturnType: ast.Type{Name: ast.TypeVoid},
				Arguments: []*ast.Argument{
					{Name: "logger", Type: ast.Type{Name: "LoggerCallback"}},
				},
			},
		},
		Interfaces: []*ast.Interface{
			{
				Name:       "LoggerCallback",
				IsCallback: true,
				Methods: []*ast.Method{
					{
						Name:       "on_log",
						ReturnType: ast.Type{Name: ast.TypeVoid},
						Arguments: []*ast.Argument{
							{Name: "message", Type: ast.Type{Name: ast.TypeString}},
						},
					},
				},
			},
		},
	}

	gen := New(schema)
	code, err := gen.Generate()

	if err != nil {
		t.Fatalf("generate error: %v", err)
	}

	// Verify callback interface
	if !strings.Contains(code, "type LoggerCallback interface") {
		t.Error("expected callback interface definition")
	}

	// Verify registry
	if !strings.Contains(code, "loggerCallbackRegistry") {
		t.Error("expected callback registry")
	}
}

// TestHasReturn tests hasReturn helper
func TestHasReturn(t *testing.T) {
	tests := []struct {
		name     string
		input    ast.Type
		expected bool
	}{
		{"void", ast.Type{Name: ast.TypeVoid}, false},
		{"i64", ast.Type{Name: ast.TypeI64}, true},
		{"string", ast.Type{Name: ast.TypeString}, true},
		{"custom", ast.Type{Name: "User"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := hasReturn(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
