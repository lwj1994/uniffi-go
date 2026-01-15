// uniffi-bindgen-dart generates Dart bindings from UDL files.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aspect-build/uniffi-go/dart-binding/generator"
	"github.com/aspect-build/uniffi-go/uniffi-go/parser"
)

func main() {
	var (
		udlFile     string
		outFile     string
		libraryName string
	)

	flag.StringVar(&udlFile, "udl", "", "Path to UDL file (required)")
	flag.StringVar(&outFile, "out", "", "Output path for Dart bindings (required)")
	flag.StringVar(&libraryName, "library", "", "Library name (default: derived from UDL filename)")
	flag.Parse()

	if udlFile == "" || outFile == "" {
		fmt.Fprintln(os.Stderr, "Error: -udl and -out flags are required")
		flag.Usage()
		os.Exit(1)
	}

	// Read UDL file
	content, err := os.ReadFile(udlFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading UDL file: %v\n", err)
		os.Exit(1)
	}

	// Parse UDL
	p := parser.NewParser(string(content))
	schema, err := p.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing UDL: %v\n", err)
		os.Exit(1)
	}

	// Derive library name if not specified
	if libraryName == "" {
		libraryName = strings.TrimSuffix(filepath.Base(udlFile), ".udl")
	}

	// Generate Dart bindings
	gen := generator.New(schema, libraryName)
	dartCode, err := gen.Generate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating Dart code: %v\n", err)
		os.Exit(1)
	}

	// Write output
	if err := os.MkdirAll(filepath.Dir(outFile), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outFile, []byte(dartCode), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing Dart file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated Dart bindings: %s\n", outFile)
}
