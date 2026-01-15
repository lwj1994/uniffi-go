// Package binding defines the interface for language binding generators.
package binding

import "github.com/aspect-build/uniffi-go/uniffi-go/ast"

// Generator is the interface that all language binding generators must implement.
type Generator interface {
	// Language returns the target language name (e.g., "dart", "kotlin", "swift").
	Language() string

	// Generate produces the binding code for the given schema.
	Generate(schema *ast.Schema, config *Config) (*Output, error)
}

// Config holds configuration options for code generation.
type Config struct {
	// LibraryName is the name of the native library (without prefix/suffix).
	LibraryName string

	// PackageName is the package/module name for the generated code.
	PackageName string

	// OutputDir is the directory where generated files will be written.
	OutputDir string

	// Additional language-specific options.
	Options map[string]string
}

// Output represents the generated code output.
type Output struct {
	// Files maps relative file paths to their content.
	Files map[string]string
}

// NewOutput creates a new Output instance.
func NewOutput() *Output {
	return &Output{
		Files: make(map[string]string),
	}
}

// AddFile adds a file to the output.
func (o *Output) AddFile(path, content string) {
	o.Files[path] = content
}
