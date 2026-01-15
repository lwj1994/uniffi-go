// uniffi-go is the core UDL parser and Go scaffolding generator.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aspect-build/uniffi-go/uniffi-go/generator/golang"
	"github.com/aspect-build/uniffi-go/uniffi-go/parser"
)

func main() {
	var (
		udlFile string
		goOut   string
	)

	flag.StringVar(&udlFile, "udl", "", "Path to UDL file (required)")
	flag.StringVar(&goOut, "out", "", "Output path for Go scaffolding")
	flag.Parse()

	if udlFile == "" {
		fmt.Fprintln(os.Stderr, "Error: -udl flag is required")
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

	// Generate Go scaffolding
	if goOut != "" {
		goGen := golang.New(schema)
		goCode, err := goGen.Generate()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating Go code: %v\n", err)
			os.Exit(1)
		}

		if err := os.MkdirAll(filepath.Dir(goOut), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
			os.Exit(1)
		}

		if err := os.WriteFile(goOut, []byte(goCode), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing Go file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Generated Go scaffolding: %s\n", goOut)
	} else {
		// Just show parsed schema info
		fmt.Println("Parsed schema:")
		fmt.Printf("  Namespace: %s\n", schema.Namespace)
		fmt.Printf("  Functions: %d\n", len(schema.Functions))
		fmt.Printf("  Dictionaries: %d\n", len(schema.Dictionaries))
		fmt.Printf("  Enums: %d\n", len(schema.Enums))
		fmt.Printf("  Errors: %d\n", len(schema.Errors))
		fmt.Printf("  Interfaces: %d\n", len(schema.Interfaces))
		fmt.Println("\nUse -out flag to generate Go scaffolding.")
		fmt.Println("For Dart bindings, use: uniffi-bindgen-dart")
	}
}
