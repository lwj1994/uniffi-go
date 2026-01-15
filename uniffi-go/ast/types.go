// Package ast defines the abstract syntax tree for UDL files.
package ast

// Schema represents a complete UDL file.
type Schema struct {
	Namespace    string
	Functions    []*Function
	Dictionaries []*Dictionary
	Enums        []*Enum
	Interfaces   []*Interface
	Errors       []*Error
}

// Function represents a standalone function.
type Function struct {
	Name       string
	ReturnType Type
	Arguments  []*Argument
	Throws     string // Error type name, empty if doesn't throw
}

// Argument represents a function/method argument.
type Argument struct {
	Name string
	Type Type
}

// Dictionary represents a record/struct type.
type Dictionary struct {
	Name   string
	Fields []*Field
}

// Field represents a dictionary field.
type Field struct {
	Name string
	Type Type
}

// Enum represents an enumeration.
type Enum struct {
	Name     string
	Variants []*EnumVariant
}

// EnumVariant represents a single enum variant.
type EnumVariant struct {
	Name string
}

// Error represents an error enum (marked with [Error]).
type Error struct {
	Name     string
	Variants []*EnumVariant
}

// Interface represents an object with methods.
type Interface struct {
	Name        string
	Constructor *Constructor
	Methods     []*Method
	IsCallback  bool // True if this is a callback interface (implemented by foreign code)
}

// Constructor represents an interface constructor.
type Constructor struct {
	Arguments []*Argument
}

// Method represents an interface method.
type Method struct {
	Name       string
	ReturnType Type
	Arguments  []*Argument
	Throws     string
}

// Type represents a type reference.
type Type struct {
	Name     string // Base type name: i8, i16, i32, i64, u8, u16, u32, u64, f32, f64, bool, string, or custom
	Optional bool   // Is this an optional type (T?)
	Sequence bool   // Is this a sequence type (sequence<T>)
	Map      bool   // Is this a map type (record<K, V>)
	KeyType  *Type  // For map types
	Inner    *Type  // For optional/sequence/map value types
}

// Primitive type constants
const (
	TypeI8     = "i8"
	TypeI16    = "i16"
	TypeI32    = "i32"
	TypeI64    = "i64"
	TypeU8     = "u8"
	TypeU16    = "u16"
	TypeU32    = "u32"
	TypeU64    = "u64"
	TypeF32    = "f32"
	TypeF64    = "f64"
	TypeBool   = "boolean"
	TypeString = "string"
	TypeBytes  = "bytes"
	TypeVoid   = "void"
)

// IsPrimitive returns true if the type is a primitive type.
func (t Type) IsPrimitive() bool {
	switch t.Name {
	case TypeI8, TypeI16, TypeI32, TypeI64,
		TypeU8, TypeU16, TypeU32, TypeU64,
		TypeF32, TypeF64, TypeBool, TypeString, TypeBytes, TypeVoid:
		return true
	}
	return false
}
