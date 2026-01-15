// Package converter provides Dart-specific type converters.
package converter

import (
	"fmt"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
	"github.com/aspect-build/uniffi-go/uniffi-go/binding"
)

// PrimitiveConverter handles primitive type conversions for Dart.
type PrimitiveConverter struct{}

// CanConvert checks if this converter can handle the given type.
func (c *PrimitiveConverter) CanConvert(t ast.Type) bool {
	return !t.Optional && !t.Sequence && !t.Map && t.IsPrimitive()
}

// TargetType returns the Dart type.
func (c *PrimitiveConverter) TargetType(t ast.Type) string {
	switch t.Name {
	case ast.TypeI8, ast.TypeI16, ast.TypeI32, ast.TypeI64,
		ast.TypeU8, ast.TypeU16, ast.TypeU32, ast.TypeU64:
		return "int"
	case ast.TypeF32, ast.TypeF64:
		return "double"
	case ast.TypeBool:
		return "bool"
	case ast.TypeString:
		return "String"
	case ast.TypeBytes:
		return "Uint8List"
	case ast.TypeVoid:
		return "void"
	default:
		return ""
	}
}

// FfiType returns the FFI type for Dart.
func (c *PrimitiveConverter) FfiType(t ast.Type) string {
	switch t.Name {
	case ast.TypeI8:
		return "Int8"
	case ast.TypeI16:
		return "Int16"
	case ast.TypeI32:
		return "Int32"
	case ast.TypeI64:
		return "Int64"
	case ast.TypeU8:
		return "Uint8"
	case ast.TypeU16:
		return "Uint16"
	case ast.TypeU32:
		return "Uint32"
	case ast.TypeU64:
		return "Uint64"
	case ast.TypeF32:
		return "Float"
	case ast.TypeF64:
		return "Double"
	case ast.TypeBool:
		return "Int8"
	case ast.TypeString:
		return "Pointer<Utf8>"
	case ast.TypeBytes:
		return "FfiBuffer"
	case ast.TypeVoid:
		return "Void"
	default:
		return ""
	}
}

// ConvertToFfi generates code to convert from Dart type to FFI type.
func (c *PrimitiveConverter) ConvertToFfi(t ast.Type, varName string) string {
	switch t.Name {
	case ast.TypeString:
		return fmt.Sprintf("%s.toNativeUtf8()", varName)
	case ast.TypeBool:
		return fmt.Sprintf("%s ? 1 : 0", varName)
	default:
		return varName
	}
}

// ConvertFromFfi generates code to convert from FFI type to Dart type.
func (c *PrimitiveConverter) ConvertFromFfi(t ast.Type, varName string) string {
	switch t.Name {
	case ast.TypeString:
		return fmt.Sprintf("%s.toDartString()", varName)
	case ast.TypeBool:
		return fmt.Sprintf("%s != 0", varName)
	default:
		return varName
	}
}

var _ binding.TypeConverter = (*PrimitiveConverter)(nil)
