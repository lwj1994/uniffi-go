// Package generator generates Dart bindings code from UDL schema.
package generator

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/aspect-build/uniffi-go/uniffi-go/ast"
)

// Generator generates Dart bindings code.
type Generator struct {
	schema      *ast.Schema
	libraryName string
}

// New creates a new Dart generator.
func New(schema *ast.Schema, libraryName string) *Generator {
	return &Generator{
		schema:      schema,
		libraryName: libraryName,
	}
}

// Generate generates the Dart bindings code.
func (g *Generator) Generate() (string, error) {
	tmpl, err := template.New("dart").Funcs(template.FuncMap{
		"dartType":            g.dartType,
		"ffiType":             g.ffiType,
		"dartFfiType":         g.dartFfiType,
		"pascalCase":          pascalCase,
		"camelCase":           camelCase,
		"snakeCase":           snakeCase,
		"hasReturn":           hasReturn,
		"convertToDart":       g.convertToDart,
		"convertToFfi":        g.convertToFfi,
		"isCallbackInterface": isCallbackInterface,
		"isObjectInterface":   isObjectInterface,
	}).Parse(dartTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	data := struct {
		*ast.Schema
		LibraryName string
	}{
		Schema:      g.schema,
		LibraryName: g.libraryName,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// dartType converts UDL type to Dart type.
func (g *Generator) dartType(t ast.Type) string {
	if t.Optional {
		inner := t
		inner.Optional = false
		return g.dartType(inner) + "?"
	}

	if t.Sequence {
		return fmt.Sprintf("List<%s>", g.dartType(*t.Inner))
	}

	if t.Map {
		return fmt.Sprintf("Map<%s, %s>", g.dartType(*t.KeyType), g.dartType(*t.Inner))
	}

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
		return pascalCase(t.Name)
	}
}

// ffiType converts UDL type to FFI native type string.
func (g *Generator) ffiType(t ast.Type) string {
	if t.Optional || t.Sequence || t.Map {
		return "FfiBuffer"
	}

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
		return "Uint64"
	}
}

// dartFfiType converts UDL type to Dart FFI type.
func (g *Generator) dartFfiType(t ast.Type) string {
	if t.Optional || t.Sequence || t.Map {
		return "FfiBuffer"
	}

	switch t.Name {
	case ast.TypeI8:
		return "int"
	case ast.TypeI16:
		return "int"
	case ast.TypeI32:
		return "int"
	case ast.TypeI64:
		return "int"
	case ast.TypeU8:
		return "int"
	case ast.TypeU16:
		return "int"
	case ast.TypeU32:
		return "int"
	case ast.TypeU64:
		return "int"
	case ast.TypeF32:
		return "double"
	case ast.TypeF64:
		return "double"
	case ast.TypeBool:
		return "int"
	case ast.TypeString:
		return "Pointer<Utf8>"
	case ast.TypeBytes:
		return "FfiBuffer"
	case ast.TypeVoid:
		return "void"
	default:
		return "int"
	}
}

func (g *Generator) convertToDart(t ast.Type, varName string) string {
	switch t.Name {
	case ast.TypeString:
		return fmt.Sprintf("%s.toDartString()", varName)
	case ast.TypeBool:
		return fmt.Sprintf("%s != 0", varName)
	default:
		return varName
	}
}

func (g *Generator) convertToFfi(t ast.Type, varName string) string {
	switch t.Name {
	case ast.TypeString:
		return fmt.Sprintf("%s.toNativeUtf8()", varName)
	case ast.TypeBool:
		return fmt.Sprintf("%s ? 1 : 0", varName)
	default:
		return varName
	}
}

func pascalCase(s string) string {
	if s == "" {
		return ""
	}
	words := splitWords(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, "")
}

func camelCase(s string) string {
	p := pascalCase(s)
	if p == "" {
		return ""
	}
	return strings.ToLower(p[:1]) + p[1:]
}

func snakeCase(s string) string {
	words := splitWords(s)
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return strings.Join(words, "_")
}

func splitWords(s string) []string {
	if strings.Contains(s, "_") {
		return strings.Split(s, "_")
	}
	var words []string
	var current strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		}
		current.WriteRune(r)
	}
	if current.Len() > 0 {
		words = append(words, current.String())
	}
	return words
}

func hasReturn(t ast.Type) bool {
	return t.Name != ast.TypeVoid
}

func isCallbackInterface(iface *ast.Interface) bool {
	return iface.IsCallback
}

func isObjectInterface(iface *ast.Interface) bool {
	return !iface.IsCallback
}

const dartTemplate = `// Code generated by uniffi-go. DO NOT EDIT.
// ignore_for_file: unused_import, camel_case_types, non_constant_identifier_names

import 'dart:ffi';
import 'package:ffi/ffi.dart';
import 'package:uniffi_go/uniffi_go.dart';

// ============================================================================
// Library Loading
// ============================================================================

final DynamicLibrary _lib = loadLibrary('{{.LibraryName}}');

// ============================================================================
// Error Types
// ============================================================================
{{range .Errors}}
enum {{pascalCase .Name}} {
{{- range .Variants}}
  {{camelCase .Name}},
{{- end}}
}

class {{pascalCase .Name}}Exception implements Exception {
  final {{pascalCase .Name}} code;
  final String message;

  {{pascalCase .Name}}Exception(this.code, this.message);

  @override
  String toString() => '{{pascalCase .Name}}Exception: $message ($code)';
}
{{end}}

// ============================================================================
// Enums
// ============================================================================
{{range .Enums}}
enum {{pascalCase .Name}} {
{{- range .Variants}}
  {{camelCase .Name}},
{{- end}}
}
{{end}}

// ============================================================================
// Dictionaries (Classes)
// ============================================================================
{{range .Dictionaries}}
class {{pascalCase .Name}} {
{{- range .Fields}}
  final {{dartType .Type}} {{camelCase .Name}};
{{- end}}

  {{pascalCase .Name}}({
{{- range .Fields}}
    required this.{{camelCase .Name}},
{{- end}}
  });
}
{{end}}

// ============================================================================
// Callback Interfaces
// ============================================================================
{{range $iface := .Interfaces}}
{{- if isCallbackInterface $iface}}

/// Callback interface {{pascalCase $iface.Name}}
/// Implement this abstract class and register it with the native code.
abstract class {{pascalCase $iface.Name}} {
{{- range $method := $iface.Methods}}
  {{dartType $method.ReturnType}} {{camelCase $method.Name}}({{range $i, $arg := $method.Arguments}}{{if $i}}, {{end}}{{dartType $arg.Type}} {{camelCase $arg.Name}}{{end}});
{{- end}}
}

/// Registry for {{pascalCase $iface.Name}} callbacks
class _{{pascalCase $iface.Name}}Registry {
  static final _{{pascalCase $iface.Name}}Registry _instance = _{{pascalCase $iface.Name}}Registry._();
  factory _{{pascalCase $iface.Name}}Registry() => _instance;
  _{{pascalCase $iface.Name}}Registry._();

  final Map<int, {{pascalCase $iface.Name}}> _callbacks = {};
  int _nextId = 0;

  int register({{pascalCase $iface.Name}} callback) {
    final id = _nextId++;
    _callbacks[id] = callback;
    return id;
  }

  void unregister(int id) {
    _callbacks.remove(id);
  }

  {{pascalCase $iface.Name}}? get(int id) => _callbacks[id];
}

final _{{camelCase $iface.Name}}Registry = _{{pascalCase $iface.Name}}Registry();
{{end}}
{{end}}

// ============================================================================
// FFI Function Bindings
// ============================================================================
{{range .Functions}}
{{- if .Throws}}
typedef _{{pascalCase .Name}}Native = FfiResult Function({{range $i, $arg := .Arguments}}{{if $i}}, {{end}}{{ffiType $arg.Type}}{{end}});
typedef _{{pascalCase .Name}}Dart = FfiResult Function({{range $i, $arg := .Arguments}}{{if $i}}, {{end}}{{dartFfiType $arg.Type}}{{end}});
{{- else}}
typedef _{{pascalCase .Name}}Native = {{ffiType .ReturnType}} Function({{range $i, $arg := .Arguments}}{{if $i}}, {{end}}{{ffiType $arg.Type}}{{end}});
typedef _{{pascalCase .Name}}Dart = {{dartFfiType .ReturnType}} Function({{range $i, $arg := .Arguments}}{{if $i}}, {{end}}{{dartFfiType $arg.Type}}{{end}});
{{- end}}
final _{{camelCase .Name}} = _lib.lookupFunction<_{{pascalCase .Name}}Native, _{{pascalCase .Name}}Dart>('uniffi_{{$.Namespace}}_fn_{{snakeCase .Name}}');
{{end}}

// ============================================================================
// Public API
// ============================================================================

class {{pascalCase .Namespace}} {
{{range $fn := .Functions}}
  static {{dartType $fn.ReturnType}} {{camelCase $fn.Name}}({{range $i, $arg := $fn.Arguments}}{{if $i}}, {{end}}{{dartType $arg.Type}} {{camelCase $arg.Name}}{{end}}) {
    {{- if $fn.Throws}}
    return checkResult(_{{camelCase $fn.Name}}({{range $i, $arg := $fn.Arguments}}{{if $i}}, {{end}}{{convertToFfi $arg.Type (camelCase $arg.Name)}}{{end}}));
    {{- else if eq $fn.ReturnType.Name "boolean"}}
    return boolFromFfi(_{{camelCase $fn.Name}}({{range $i, $arg := $fn.Arguments}}{{if $i}}, {{end}}{{convertToFfi $arg.Type (camelCase $arg.Name)}}{{end}}));
    {{- else if hasReturn $fn.ReturnType}}
    return _{{camelCase $fn.Name}}({{range $i, $arg := $fn.Arguments}}{{if $i}}, {{end}}{{convertToFfi $arg.Type (camelCase $arg.Name)}}{{end}});
    {{- else}}
    _{{camelCase $fn.Name}}({{range $i, $arg := $fn.Arguments}}{{if $i}}, {{end}}{{convertToFfi $arg.Type (camelCase $arg.Name)}}{{end}});
    {{- end}}
  }
{{end}}
}
`
