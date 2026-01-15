package ast

import (
	"testing"
)

// TestTypeIsPrimitive tests the IsPrimitive method
func TestTypeIsPrimitive(t *testing.T) {
	primitiveTypes := []string{
		TypeI8, TypeI16, TypeI32, TypeI64,
		TypeU8, TypeU16, TypeU32, TypeU64,
		TypeF32, TypeF64,
		TypeBool, TypeString, TypeBytes, TypeVoid,
	}

	for _, typeName := range primitiveTypes {
		t.Run(typeName, func(t *testing.T) {
			typ := Type{Name: typeName}
			if !typ.IsPrimitive() {
				t.Errorf("expected %q to be primitive", typeName)
			}
		})
	}
}

// TestTypeIsNotPrimitive tests that custom types are not primitive
func TestTypeIsNotPrimitive(t *testing.T) {
	customTypes := []string{
		"CustomType",
		"User",
		"MyStruct",
		"",
	}

	for _, typeName := range customTypes {
		t.Run(typeName, func(t *testing.T) {
			typ := Type{Name: typeName}
			if typ.IsPrimitive() {
				t.Errorf("expected %q to not be primitive", typeName)
			}
		})
	}
}

// TestTypeOptional tests optional type handling
func TestTypeOptional(t *testing.T) {
	typ := Type{
		Name:     TypeString,
		Optional: true,
	}

	if !typ.Optional {
		t.Error("expected type to be optional")
	}

	if typ.Name != TypeString {
		t.Errorf("expected name %q, got %q", TypeString, typ.Name)
	}
}

// TestTypeSequence tests sequence type handling
func TestTypeSequence(t *testing.T) {
	innerType := Type{Name: TypeI64}

	typ := Type{
		Name:     "sequence",
		Sequence: true,
		Inner:    &innerType,
	}

	if !typ.Sequence {
		t.Error("expected type to be sequence")
	}

	if typ.Inner == nil {
		t.Fatal("expected inner type, got nil")
	}

	if typ.Inner.Name != TypeI64 {
		t.Errorf("expected inner type %q, got %q", TypeI64, typ.Inner.Name)
	}
}

// TestTypeMap tests map type handling
func TestTypeMap(t *testing.T) {
	keyType := Type{Name: TypeString}
	valueType := Type{Name: TypeI64}

	typ := Type{
		Name:    "record",
		Map:     true,
		KeyType: &keyType,
		Inner:   &valueType,
	}

	if !typ.Map {
		t.Error("expected type to be map")
	}

	if typ.KeyType == nil {
		t.Fatal("expected key type, got nil")
	}

	if typ.KeyType.Name != TypeString {
		t.Errorf("expected key type %q, got %q", TypeString, typ.KeyType.Name)
	}

	if typ.Inner == nil {
		t.Fatal("expected value type, got nil")
	}

	if typ.Inner.Name != TypeI64 {
		t.Errorf("expected value type %q, got %q", TypeI64, typ.Inner.Name)
	}
}

// TestTypeNestedComplex tests nested complex types
func TestTypeNestedComplex(t *testing.T) {
	// sequence<string?>
	innerStringType := Type{
		Name:     TypeString,
		Optional: true,
	}

	sequenceType := Type{
		Name:     "sequence",
		Sequence: true,
		Inner:    &innerStringType,
	}

	if !sequenceType.Sequence {
		t.Error("expected sequence type")
	}

	if sequenceType.Inner == nil {
		t.Fatal("expected inner type")
	}

	if !sequenceType.Inner.Optional {
		t.Error("expected inner type to be optional")
	}

	if sequenceType.Inner.Name != TypeString {
		t.Errorf("expected inner type %q, got %q", TypeString, sequenceType.Inner.Name)
	}
}

// TestSchema tests the Schema structure
func TestSchema(t *testing.T) {
	schema := &Schema{
		Namespace: "test_app",
		Functions: []*Function{
			{
				Name:       "test_func",
				ReturnType: Type{Name: TypeVoid},
			},
		},
		Dictionaries: []*Dictionary{
			{
				Name: "TestDict",
				Fields: []*Field{
					{Name: "id", Type: Type{Name: TypeI64}},
				},
			},
		},
		Enums: []*Enum{
			{
				Name: "TestEnum",
				Variants: []*EnumVariant{
					{Name: "Variant1"},
				},
			},
		},
		Errors: []*Error{
			{
				Name: "TestError",
				Variants: []*EnumVariant{
					{Name: "Error1"},
				},
			},
		},
		Interfaces: []*Interface{
			{
				Name: "TestInterface",
				Methods: []*Method{
					{Name: "method1", ReturnType: Type{Name: TypeVoid}},
				},
			},
		},
	}

	if schema.Namespace != "test_app" {
		t.Errorf("expected namespace 'test_app', got %q", schema.Namespace)
	}

	if len(schema.Functions) != 1 {
		t.Errorf("expected 1 function, got %d", len(schema.Functions))
	}

	if len(schema.Dictionaries) != 1 {
		t.Errorf("expected 1 dictionary, got %d", len(schema.Dictionaries))
	}

	if len(schema.Enums) != 1 {
		t.Errorf("expected 1 enum, got %d", len(schema.Enums))
	}

	if len(schema.Errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(schema.Errors))
	}

	if len(schema.Interfaces) != 1 {
		t.Errorf("expected 1 interface, got %d", len(schema.Interfaces))
	}
}

// TestFunction tests the Function structure
func TestFunction(t *testing.T) {
	fn := &Function{
		Name:       "calculate",
		ReturnType: Type{Name: TypeI64},
		Arguments: []*Argument{
			{Name: "a", Type: Type{Name: TypeI64}},
			{Name: "b", Type: Type{Name: TypeI64}},
		},
		Throws: "CalculationError",
	}

	if fn.Name != "calculate" {
		t.Errorf("expected name 'calculate', got %q", fn.Name)
	}

	if fn.ReturnType.Name != TypeI64 {
		t.Errorf("expected return type %q, got %q", TypeI64, fn.ReturnType.Name)
	}

	if len(fn.Arguments) != 2 {
		t.Errorf("expected 2 arguments, got %d", len(fn.Arguments))
	}

	if fn.Throws != "CalculationError" {
		t.Errorf("expected throws 'CalculationError', got %q", fn.Throws)
	}
}

// TestDictionary tests the Dictionary structure
func TestDictionary(t *testing.T) {
	dict := &Dictionary{
		Name: "User",
		Fields: []*Field{
			{Name: "id", Type: Type{Name: TypeI64}},
			{Name: "name", Type: Type{Name: TypeString}},
			{Name: "email", Type: Type{Name: TypeString, Optional: true}},
		},
	}

	if dict.Name != "User" {
		t.Errorf("expected name 'User', got %q", dict.Name)
	}

	if len(dict.Fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(dict.Fields))
	}

	// Check optional field
	emailField := dict.Fields[2]
	if !emailField.Type.Optional {
		t.Error("expected email field to be optional")
	}
}

// TestEnum tests the Enum structure
func TestEnum(t *testing.T) {
	enum := &Enum{
		Name: "Status",
		Variants: []*EnumVariant{
			{Name: "Pending"},
			{Name: "Active"},
			{Name: "Completed"},
		},
	}

	if enum.Name != "Status" {
		t.Errorf("expected name 'Status', got %q", enum.Name)
	}

	if len(enum.Variants) != 3 {
		t.Errorf("expected 3 variants, got %d", len(enum.Variants))
	}

	expectedVariants := []string{"Pending", "Active", "Completed"}
	for i, expected := range expectedVariants {
		if enum.Variants[i].Name != expected {
			t.Errorf("variant %d: expected %q, got %q", i, expected, enum.Variants[i].Name)
		}
	}
}

// TestError tests the Error structure
func TestError(t *testing.T) {
	err := &Error{
		Name: "DatabaseError",
		Variants: []*EnumVariant{
			{Name: "ConnectionFailed"},
			{Name: "QueryFailed"},
		},
	}

	if err.Name != "DatabaseError" {
		t.Errorf("expected name 'DatabaseError', got %q", err.Name)
	}

	if len(err.Variants) != 2 {
		t.Errorf("expected 2 variants, got %d", len(err.Variants))
	}
}

// TestInterface tests the Interface structure
func TestInterface(t *testing.T) {
	iface := &Interface{
		Name: "Calculator",
		Constructor: &Constructor{
			Arguments: []*Argument{
				{Name: "name", Type: Type{Name: TypeString}},
			},
		},
		Methods: []*Method{
			{
				Name:       "add",
				ReturnType: Type{Name: TypeI64},
				Arguments: []*Argument{
					{Name: "a", Type: Type{Name: TypeI64}},
					{Name: "b", Type: Type{Name: TypeI64}},
				},
			},
		},
		IsCallback: false,
	}

	if iface.Name != "Calculator" {
		t.Errorf("expected name 'Calculator', got %q", iface.Name)
	}

	if iface.Constructor == nil {
		t.Fatal("expected constructor, got nil")
	}

	if len(iface.Constructor.Arguments) != 1 {
		t.Errorf("expected 1 constructor argument, got %d", len(iface.Constructor.Arguments))
	}

	if len(iface.Methods) != 1 {
		t.Errorf("expected 1 method, got %d", len(iface.Methods))
	}

	if iface.IsCallback {
		t.Error("expected interface to not be callback")
	}
}

// TestCallbackInterface tests callback interface flag
func TestCallbackInterface(t *testing.T) {
	iface := &Interface{
		Name: "EventHandler",
		Methods: []*Method{
			{
				Name:       "on_event",
				ReturnType: Type{Name: TypeVoid},
				Arguments: []*Argument{
					{Name: "data", Type: Type{Name: TypeString}},
				},
			},
		},
		IsCallback: true,
	}

	if !iface.IsCallback {
		t.Error("expected interface to be callback")
	}

	if iface.Constructor != nil {
		t.Error("callback interface should not have constructor")
	}
}

// TestMethod tests the Method structure
func TestMethod(t *testing.T) {
	method := &Method{
		Name:       "divide",
		ReturnType: Type{Name: TypeI64},
		Arguments: []*Argument{
			{Name: "a", Type: Type{Name: TypeI64}},
			{Name: "b", Type: Type{Name: TypeI64}},
		},
		Throws: "ArithmeticError",
	}

	if method.Name != "divide" {
		t.Errorf("expected name 'divide', got %q", method.Name)
	}

	if method.ReturnType.Name != TypeI64 {
		t.Errorf("expected return type %q, got %q", TypeI64, method.ReturnType.Name)
	}

	if len(method.Arguments) != 2 {
		t.Errorf("expected 2 arguments, got %d", len(method.Arguments))
	}

	if method.Throws != "ArithmeticError" {
		t.Errorf("expected throws 'ArithmeticError', got %q", method.Throws)
	}
}

// TestPrimitiveTypeConstants tests all primitive type constants
func TestPrimitiveTypeConstants(t *testing.T) {
	constants := map[string]string{
		"TypeI8":     TypeI8,
		"TypeI16":    TypeI16,
		"TypeI32":    TypeI32,
		"TypeI64":    TypeI64,
		"TypeU8":     TypeU8,
		"TypeU16":    TypeU16,
		"TypeU32":    TypeU32,
		"TypeU64":    TypeU64,
		"TypeF32":    TypeF32,
		"TypeF64":    TypeF64,
		"TypeBool":   TypeBool,
		"TypeString": TypeString,
		"TypeBytes":  TypeBytes,
		"TypeVoid":   TypeVoid,
	}

	for name, value := range constants {
		if value == "" {
			t.Errorf("constant %s should not be empty", name)
		}
	}
}
