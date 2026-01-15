// Package binding defines interfaces for language bindings generation.
package binding

import "github.com/aspect-build/uniffi-go/uniffi-go/ast"

// TypeConverter converts UDL types to target language types.
type TypeConverter interface {
	// CanConvert checks if this converter can handle the given type
	CanConvert(t ast.Type) bool

	// TargetType returns the target language type string
	TargetType(t ast.Type) string

	// FfiType returns the FFI type string for the target language
	FfiType(t ast.Type) string

	// ConvertToFfi generates code to convert from target type to FFI type
	ConvertToFfi(t ast.Type, varName string) string

	// ConvertFromFfi generates code to convert from FFI type to target type
	ConvertFromFfi(t ast.Type, varName string) string
}

// EnumConverter handles enum type conversion.
type EnumConverter interface {
	TypeConverter

	// GenerateEnumDefinition generates the enum definition code
	GenerateEnumDefinition(enum *ast.Enum) string
}

// ErrorConverter handles error enum type conversion.
type ErrorConverter interface {
	TypeConverter

	// GenerateErrorDefinition generates the error enum definition code
	GenerateErrorDefinition(err *ast.Error) string
}

// StructConverter handles struct/dictionary type conversion.
type StructConverter interface {
	TypeConverter

	// GenerateStructDefinition generates the struct definition code
	GenerateStructDefinition(dict *ast.Dictionary) string
}

// CallbackConverter handles callback interface conversion.
type CallbackConverter interface {
	TypeConverter

	// GenerateCallbackDefinition generates the callback interface definition
	GenerateCallbackDefinition(iface *ast.Interface) string

	// GenerateCallbackRegistry generates the callback registry code
	GenerateCallbackRegistry(iface *ast.Interface) string
}

// InterfaceConverter handles object interface conversion.
type InterfaceConverter interface {
	TypeConverter

	// GenerateInterfaceDefinition generates the interface definition
	GenerateInterfaceDefinition(iface *ast.Interface) string

	// GenerateConstructor generates constructor code
	GenerateConstructor(iface *ast.Interface) string

	// GenerateMethod generates method code
	GenerateMethod(iface *ast.Interface, method *ast.Method) string
}

// FunctionConverter handles standalone function conversion.
type FunctionConverter interface {
	// GenerateFunctionSignature generates the function signature
	GenerateFunctionSignature(fn *ast.Function) string

	// GenerateFunctionBody generates the function implementation
	GenerateFunctionBody(fn *ast.Function) string

	// GenerateFfiBinding generates the FFI binding code
	GenerateFfiBinding(fn *ast.Function) string
}

// ConverterRegistry manages all type converters.
type ConverterRegistry struct {
	converters []TypeConverter
}

// NewConverterRegistry creates a new converter registry.
func NewConverterRegistry() *ConverterRegistry {
	return &ConverterRegistry{
		converters: make([]TypeConverter, 0),
	}
}

// Register adds a converter to the registry.
func (r *ConverterRegistry) Register(converter TypeConverter) {
	r.converters = append(r.converters, converter)
}

// FindConverter finds a converter that can handle the given type.
func (r *ConverterRegistry) FindConverter(t ast.Type) TypeConverter {
	for _, converter := range r.converters {
		if converter.CanConvert(t) {
			return converter
		}
	}
	return nil
}

// TargetType converts a UDL type to target language type.
func (r *ConverterRegistry) TargetType(t ast.Type) string {
	converter := r.FindConverter(t)
	if converter != nil {
		return converter.TargetType(t)
	}
	return ""
}

// FfiType converts a UDL type to FFI type.
func (r *ConverterRegistry) FfiType(t ast.Type) string {
	converter := r.FindConverter(t)
	if converter != nil {
		return converter.FfiType(t)
	}
	return ""
}

// ConvertToFfi generates conversion code from target type to FFI type.
func (r *ConverterRegistry) ConvertToFfi(t ast.Type, varName string) string {
	converter := r.FindConverter(t)
	if converter != nil {
		return converter.ConvertToFfi(t, varName)
	}
	return varName
}

// ConvertFromFfi generates conversion code from FFI type to target type.
func (r *ConverterRegistry) ConvertFromFfi(t ast.Type, varName string) string {
	converter := r.FindConverter(t)
	if converter != nil {
		return converter.ConvertFromFfi(t, varName)
	}
	return varName
}
