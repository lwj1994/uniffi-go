// Package converter provides Dart-specific type converters.
package converter

import (
	"bytes"
	"text/template"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
	"github.com/aspect-build/uniffi-go/uniffi-go/binding"
)

// EnumConverter handles enum type conversions for Dart.
type EnumConverter struct {
	schema *ast.Schema
}

// NewEnumConverter creates a new enum converter.
func NewEnumConverter(schema *ast.Schema) *EnumConverter {
	return &EnumConverter{schema: schema}
}

// CanConvert checks if this is an enum type.
func (c *EnumConverter) CanConvert(t ast.Type) bool {
	if t.Optional || t.Sequence || t.Map || t.IsPrimitive() {
		return false
	}
	// Check if it's an enum in the schema
	for _, enum := range c.schema.Enums {
		if enum.Name == t.Name {
			return true
		}
	}
	return false
}

// TargetType returns the Dart enum type.
func (c *EnumConverter) TargetType(t ast.Type) string {
	return pascalCase(t.Name)
}

// FfiType returns the FFI type for enum (int32).
func (c *EnumConverter) FfiType(t ast.Type) string {
	return "Int32"
}

// ConvertToFfi converts Dart enum to FFI int.
func (c *EnumConverter) ConvertToFfi(t ast.Type, varName string) string {
	return varName + ".index"
}

// ConvertFromFfi converts FFI int to Dart enum.
func (c *EnumConverter) ConvertFromFfi(t ast.Type, varName string) string {
	enumName := pascalCase(t.Name)
	return enumName + ".values[" + varName + "]"
}

// GenerateEnumDefinition generates the enum definition code.
func (c *EnumConverter) GenerateEnumDefinition(enum *ast.Enum) string {
	tmpl := template.Must(template.New("enum").Funcs(template.FuncMap{
		"pascalCase": pascalCase,
		"camelCase":  camelCase,
	}).Parse(enumTemplate))

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, enum); err != nil {
		return ""
	}
	return buf.String()
}

const enumTemplate = `enum {{pascalCase .Name}} {
{{- range .Variants}}
  {{camelCase .Name}},
{{- end}}
}
`

var _ binding.TypeConverter = (*EnumConverter)(nil)
var _ binding.EnumConverter = (*EnumConverter)(nil)
