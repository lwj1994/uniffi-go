// Package converter provides Dart-specific type converters.
package converter

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
	"github.com/aspect-build/uniffi-go/uniffi-go/binding"
)

// CallbackConverter handles callback interface conversions for Dart.
type CallbackConverter struct {
	registry *binding.ConverterRegistry
}

// NewCallbackConverter creates a new callback converter.
func NewCallbackConverter(registry *binding.ConverterRegistry) *CallbackConverter {
	return &CallbackConverter{registry: registry}
}

// CanConvert checks if this converter can handle the given type.
func (c *CallbackConverter) CanConvert(t ast.Type) bool {
	// Callback interfaces are referenced by handle (uint64)
	return false // Callbacks are not regular types
}

// TargetType returns the Dart type.
func (c *CallbackConverter) TargetType(t ast.Type) string {
	return "int" // Callback handle
}

// FfiType returns the FFI type.
func (c *CallbackConverter) FfiType(t ast.Type) string {
	return "Uint64" // Callback handle
}

// ConvertToFfi generates code to convert callback to FFI.
func (c *CallbackConverter) ConvertToFfi(t ast.Type, varName string) string {
	return varName // Handle is already uint64
}

// ConvertFromFfi generates code to convert FFI to callback.
func (c *CallbackConverter) ConvertFromFfi(t ast.Type, varName string) string {
	return varName // Handle is uint64
}

// GenerateCallbackDefinition generates the callback interface definition.
func (c *CallbackConverter) GenerateCallbackDefinition(iface *ast.Interface) string {
	tmpl := template.Must(template.New("callback").Funcs(template.FuncMap{
		"pascalCase": pascalCase,
		"camelCase":  camelCase,
		"dartType":   c.dartType,
	}).Parse(callbackTemplate))

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, iface); err != nil {
		return ""
	}
	return buf.String()
}

// GenerateCallbackRegistry generates the callback registry code.
func (c *CallbackConverter) GenerateCallbackRegistry(iface *ast.Interface) string {
	tmpl := template.Must(template.New("registry").Funcs(template.FuncMap{
		"pascalCase": pascalCase,
		"camelCase":  camelCase,
	}).Parse(registryTemplate))

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, iface); err != nil {
		return ""
	}
	return buf.String()
}

func (c *CallbackConverter) dartType(t ast.Type) string {
	if t.Optional {
		inner := t
		inner.Optional = false
		return c.dartType(inner) + "?"
	}

	if t.Sequence {
		return fmt.Sprintf("List<%s>", c.dartType(*t.Inner))
	}

	if t.Map {
		return fmt.Sprintf("Map<%s, %s>", c.dartType(*t.KeyType), c.dartType(*t.Inner))
	}

	if converter := c.registry.FindConverter(t); converter != nil {
		return converter.TargetType(t)
	}

	// Custom type (enum, struct, etc.)
	return pascalCase(t.Name)
}

const callbackTemplate = `
/// Callback interface {{pascalCase .Name}}
/// Implement this abstract class and register it with the native code.
abstract class {{pascalCase .Name}} {
{{- range .Methods}}
  {{dartType .ReturnType}} {{camelCase .Name}}({{range $i, $arg := .Arguments}}{{if $i}}, {{end}}{{dartType $arg.Type}} {{camelCase $arg.Name}}{{end}});
{{- end}}
}
`

const registryTemplate = `
/// Registry for {{pascalCase .Name}} callbacks
class _{{pascalCase .Name}}Registry {
  static final _{{pascalCase .Name}}Registry _instance = 
      _{{pascalCase .Name}}Registry._();
  factory _{{pascalCase .Name}}Registry() => _instance;
  _{{pascalCase .Name}}Registry._();

  final Map<int, {{pascalCase .Name}}> _callbacks = {};
  int _nextId = 0;

  int register({{pascalCase .Name}} callback) {
    final id = _nextId++;
    _callbacks[id] = callback;
    return id;
  }

  void unregister(int id) {
    _callbacks.remove(id);
  }

  {{pascalCase .Name}}? get(int id) => _callbacks[id];
}

final _{{camelCase .Name}}Registry = _{{pascalCase .Name}}Registry();
`

var _ binding.TypeConverter = (*CallbackConverter)(nil)
var _ binding.CallbackConverter = (*CallbackConverter)(nil)
