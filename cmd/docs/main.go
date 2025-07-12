// Package main provides the entry point for generating Keplor Core API documentation.
// It parses command line arguments and generates various documentation formats
// including OpenAPI specifications, Markdown documentation, and HTML documentation.
//
// The package is organized into the following components:
//   - Command line parsing: Flag-based configuration for documentation generation
//   - Documentation generation: Multi-format documentation creation
//   - Output management: File and directory handling for generated documentation
//
// Example usage:
//
//	go run cmd/docs/main.go --verbose --output ./docs/generated
//	# Will generate comprehensive API documentation in multiple formats
//
// Dependencies:
//   - docs: Documentation generation utilities and templates
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/KeplorStudios/keplor-core/docs"
)

// main is the entry point for the documentation generation command.
// It parses command line flags and generates comprehensive API documentation.
func main() {
	// Define command line flags
	var (
		sourcePath      = flag.String("source", ".", "Source directory to scan for documentation")
		outputPath      = flag.String("output", "./docs/generated", "Output directory for generated documentation")
		title           = flag.String("title", "Keplor Core API", "API documentation title")
		description     = flag.String("description", "Comprehensive API documentation for Keplor Core services", "API description")
		version         = flag.String("version", "1.0.0", "API version")
		baseURL         = flag.String("base-url", "http://localhost:8080", "Base URL for the API")
		includeExamples = flag.Bool("examples", true, "Include example requests and responses")
		includeTests    = flag.Bool("tests", false, "Include test files in documentation")
		verbose         = flag.Bool("verbose", false, "Enable verbose logging")
	)

	// Set custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s [flags]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s --verbose --output ./docs/generated\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --source ./internal --title \"My API\" --version 2.0.0\n", os.Args[0])
	}

	flag.Parse()

	fmt.Println("🔍 Keplor Core Documentation Generator")
	fmt.Println("=====================================")

	// Validate source path
	if _, err := os.Stat(*sourcePath); os.IsNotExist(err) {
		log.Fatalf("❌ Source path does not exist: %s", *sourcePath)
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outputPath, 0755); err != nil {
		log.Fatalf("❌ Failed to create output directory: %v", err)
	}

	// Create configuration
	config := &docs.Config{
		SourcePath:      *sourcePath,
		OutputPath:      *outputPath,
		Title:           *title,
		Description:     *description,
		Version:         *version,
		BaseURL:         *baseURL,
		IncludeExamples: *includeExamples,
		IncludeTests:    *includeTests,
	}

	if *verbose {
		fmt.Printf("📁 Source: %s\n", *sourcePath)
		fmt.Printf("📁 Output: %s\n", *outputPath)
		fmt.Printf("📝 Title: %s\n", *title)
		fmt.Printf("📋 Description: %s\n", *description)
		fmt.Printf("🏷️  Version: %s\n", *version)
		fmt.Printf("🌐 Base URL: %s\n", *baseURL)
		fmt.Printf("📊 Include Examples: %t\n", *includeExamples)
		fmt.Printf("🧪 Include Tests: %t\n", *includeTests)
		fmt.Println()
	}

	// Create documentation generator
	fmt.Println("🔧 Creating documentation generator...")
	generator := docs.NewDocumentationGenerator(config)

	// Generate documentation
	fmt.Println("🚀 Starting documentation generation...")
	startTime := time.Now()
	if err := generator.Generate(); err != nil {
		log.Fatalf("❌ Failed to generate documentation: %v", err)
	}

	duration := time.Since(startTime)
	if *verbose {
		fmt.Printf("⏱️  Documentation generation completed in %v\n", duration)
		fmt.Printf("📁 Output files created in: %s\n", *outputPath)
		fmt.Println("📄 Generated files:")
		fmt.Println("  - openapi.json (OpenAPI specification)")
		fmt.Println("  - README.md (Markdown documentation)")
		fmt.Println("  - index.html (HTML documentation)")
		fmt.Println("  - api-client.js (JavaScript API client)")
		fmt.Println("  - backend-integration.md (Backend integration guide)")
	} else {
		fmt.Printf("✅ Documentation generated successfully in %v\n", duration)
		fmt.Printf("📁 Output directory: %s\n", *outputPath)
	}
}
