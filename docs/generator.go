// Package docs provides automatic documentation generation for the Keplor Core API.
// It parses code comments, struct tags, and generates comprehensive API documentation
// including OpenAPI specifications, Markdown docs, HTML docs, and client libraries.
//
// The package is organized into the following components:
//   - DocumentationGenerator: Main generator for parsing and creating documentation
//   - Code parsing: AST-based code analysis for extracting documentation
//   - Template generation: Multiple output formats (JSON, Markdown, HTML, JS)
//   - OpenAPI integration: OpenAPI 3.0 specification generation
//
// Example usage:
//
//	config := &docs.Config{
//	    SourcePath: "./internal",
//	    OutputPath: "./docs/generated",
//	    Title:      "Keplor Core API",
//	}
//	generator := docs.NewDocumentationGenerator(config)
//	err := generator.Generate()
//
// Dependencies:
//   - go/ast: Abstract syntax tree parsing
//   - go/parser: Go source code parsing
//   - text/template: Template-based documentation generation
//   - encoding/json: JSON output generation
package docs

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"text/template"
	"time"

	"gopkg.in/yaml.v3"
)

// DocumentationGenerator generates comprehensive API documentation from Go source code.
// It parses AST nodes, extracts documentation comments, and generates multiple output formats
// including OpenAPI specifications, Markdown documentation, and client libraries.
//
// Fields:
//   - config: Configuration settings for documentation generation
//   - apiDocs: Complete API documentation structure
//   - components: Reusable components extracted from code
//   - endpoints: Detailed endpoint information for documentation
type DocumentationGenerator struct {
	config     *Config
	apiDocs    *APIDocumentation
	components map[string]*Component
	endpoints  map[string]*EndpointInfo
}

// Config holds configuration for documentation generation.
// It contains all settings needed to customize the documentation output.
//
// Fields:
//   - SourcePath: Directory containing Go source files to parse
//   - OutputPath: Directory where generated documentation will be saved
//   - Title: API documentation title
//   - Description: API description for documentation
//   - Version: API version number
//   - BaseURL: Base URL for API endpoints
//   - IncludeExamples: Whether to include example requests/responses
//   - IncludeTests: Whether to include test files in parsing
type Config struct {
	SourcePath      string
	OutputPath      string
	Title           string
	Description     string
	Version         string
	BaseURL         string
	IncludeExamples bool
	IncludeTests    bool
}

// APIDocumentation represents the complete API documentation.
type APIDocumentation struct {
	Info        *Info            `json:"info"`
	Paths       map[string]*Path `json:"paths"`
	Components  *Components      `json:"components"`
	GeneratedAt time.Time        `json:"generated_at"`
	Endpoints   []*EndpointInfo  `json:"endpoints,omitempty"`
}

// Info contains API metadata.
type Info struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Version     string `json:"version"`
	BaseURL     string `json:"base_url"`
}

// Path represents an API endpoint path with its associated methods and metadata.
// It contains comprehensive information about an API endpoint including all HTTP methods,
// parameters, responses, and examples for documentation generation.
//
// Fields:
//   - Summary: Brief description of the endpoint
//   - Description: Detailed description of the endpoint functionality
//   - Methods: Map of HTTP methods (GET, POST, etc.) to their implementations
//   - Parameters: List of path and query parameters
//   - Responses: Map of HTTP status codes to response definitions
//   - Tags: Categories for grouping related endpoints
//   - Examples: Example requests and responses for the endpoint
type Path struct {
	Summary     string                 `json:"summary"`
	Description string                 `json:"description"`
	Methods     map[string]*Method     `json:"methods"`
	Parameters  []*Parameter           `json:"parameters,omitempty"`
	Responses   map[string]*Response   `json:"responses"`
	Tags        []string               `json:"tags"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
}

// Method represents an HTTP method for an endpoint.
// It defines the behavior and requirements for a specific HTTP method on an endpoint.
//
// Fields:
//   - Summary: Brief description of the method
//   - Description: Detailed description of the method functionality
//   - Parameters: List of parameters for this method
//   - RequestBody: Request body definition for methods that accept data
//   - Responses: Map of HTTP status codes to response definitions
//   - Tags: Categories for grouping related methods
//   - Examples: Example requests and responses for this method
type Method struct {
	Summary     string                 `json:"summary"`
	Description string                 `json:"description"`
	Parameters  []*Parameter           `json:"parameters,omitempty"`
	RequestBody *RequestBody           `json:"requestBody,omitempty"`
	Responses   map[string]*Response   `json:"responses"`
	Tags        []string               `json:"tags"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
}

// Parameter represents an API parameter.
// It defines a parameter that can be passed to an API endpoint, including validation rules.
//
// Fields:
//   - Name: Parameter name
//   - In: Location of the parameter (path, query, header, cookie)
//   - Description: Human-readable description of the parameter
//   - Required: Whether the parameter is required
//   - Type: Data type of the parameter
//   - Format: Format specification for the parameter
//   - Example: Example value for the parameter
//   - Validation: Validation rules for the parameter
type Parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Description string      `json:"description"`
	Required    bool        `json:"required"`
	Type        string      `json:"type"`
	Format      string      `json:"format,omitempty"`
	Example     interface{} `json:"example,omitempty"`
	Validation  *Validation `json:"validation,omitempty"`
}

// RequestBody represents a request body.
// It defines the structure and validation rules for request body data.
//
// Fields:
//   - Description: Human-readable description of the request body
//   - Required: Whether the request body is required
//   - Content: Map of content types to media type definitions
//   - Examples: Example request bodies for different scenarios
type RequestBody struct {
	Description string                 `json:"description"`
	Required    bool                   `json:"required"`
	Content     map[string]*MediaType  `json:"content"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
}

// Response represents an API response.
// It defines the structure and metadata for API responses.
//
// Fields:
//   - Description: Human-readable description of the response
//   - Content: Map of content types to media type definitions
//   - Headers: Map of header names to header definitions
//   - Examples: Example responses for different scenarios
type Response struct {
	Description string                 `json:"description"`
	Content     map[string]*MediaType  `json:"content,omitempty"`
	Headers     map[string]*Header     `json:"headers,omitempty"`
	Examples    map[string]interface{} `json:"examples,omitempty"`
}

// MediaType represents a media type (e.g., application/json).
type MediaType struct {
	Schema   *Schema                `json:"schema,omitempty"`
	Examples map[string]interface{} `json:"examples,omitempty"`
}

// Schema represents a JSON schema.
type Schema struct {
	Type        string             `json:"type,omitempty"`
	Format      string             `json:"format,omitempty"`
	Description string             `json:"description,omitempty"`
	Properties  map[string]*Schema `json:"properties,omitempty"`
	Required    []string           `json:"required,omitempty"`
	Example     interface{}        `json:"example,omitempty"`
	Enum        []interface{}      `json:"enum,omitempty"`
	MinLength   *int               `json:"minLength,omitempty"`
	MaxLength   *int               `json:"maxLength,omitempty"`
	Pattern     string             `json:"pattern,omitempty"`
	Items       *Schema            `json:"items,omitempty"`
	Ref         string             `json:"$ref,omitempty"`
}

// Header represents an HTTP header.
type Header struct {
	Description string `json:"description"`
	Type        string `json:"type"`
	Format      string `json:"format,omitempty"`
	Example     string `json:"example,omitempty"`
}

// Validation represents field validation rules.
type Validation struct {
	Required  bool     `json:"required,omitempty"`
	MinLength *int     `json:"minLength,omitempty"`
	MaxLength *int     `json:"maxLength,omitempty"`
	Pattern   string   `json:"pattern,omitempty"`
	Enum      []string `json:"enum,omitempty"`
	Format    string   `json:"format,omitempty"`
}

// Components represents reusable components for the API specification.
// It contains schemas, parameters, request bodies, responses, and headers that can be
// referenced throughout the API documentation to avoid duplication.
//
// Fields:
//   - Schemas: Reusable data type definitions
//   - Parameters: Reusable parameter definitions
//   - RequestBodies: Reusable request body definitions
//   - Responses: Reusable response definitions
//   - Headers: Reusable header definitions
type Components struct {
	Schemas       map[string]*Schema      `json:"schemas,omitempty"`
	Parameters    map[string]*Parameter   `json:"parameters,omitempty"`
	RequestBodies map[string]*RequestBody `json:"requestBodies,omitempty"`
	Responses     map[string]*Response    `json:"responses,omitempty"`
	Headers       map[string]*Header      `json:"headers,omitempty"`
}

// Component represents a reusable component.
// It defines a reusable component that can be referenced in the API specification.
//
// Fields:
//   - Name: Unique name for the component
//   - Type: Type of component (schema, parameter, etc.)
//   - Description: Human-readable description of the component
//   - Schema: Data structure definition for the component
//   - Examples: Example values for the component
type Component struct {
	Name        string
	Type        string
	Description string
	Schema      *Schema
	Examples    map[string]interface{}
}

// EndpointInfo represents detailed endpoint information for documentation.
// It contains comprehensive information about an API endpoint for documentation generation.
//
// Fields:
//   - Path: URL path of the endpoint
//   - Method: HTTP method (GET, POST, etc.)
//   - Summary: Brief description of the endpoint
//   - Description: Detailed description of the endpoint
//   - Tags: Categories for grouping related endpoints
//   - Auth: Whether authentication is required
//   - Request: Request body and parameter information
//   - Responses: Map of status codes to response information
//   - Examples: Example requests and responses
type EndpointInfo struct {
	Path        string                   `json:"path"`
	Method      string                   `json:"method"`
	Summary     string                   `json:"summary"`
	Description string                   `json:"description"`
	Tags        []string                 `json:"tags"`
	Auth        bool                     `json:"auth"`
	Request     *RequestInfo             `json:"request,omitempty"`
	Responses   map[string]*ResponseInfo `json:"responses"`
	Examples    map[string]interface{}   `json:"examples,omitempty"`
}

// RequestInfo represents request information.
// It contains details about the request body, schema, and validation rules.
//
// Fields:
//   - ContentType: MIME type of the request content
//   - Schema: Data structure definition for the request
//   - Example: Example request data
//   - Validation: Validation rules for the request
type RequestInfo struct {
	ContentType string                 `json:"content_type"`
	Schema      *Schema                `json:"schema,omitempty"`
	Example     interface{}            `json:"example,omitempty"`
	Validation  map[string]*Validation `json:"validation,omitempty"`
}

// ResponseInfo represents response information.
// It contains details about the response structure and content.
//
// Fields:
//   - Description: Human-readable description of the response
//   - ContentType: MIME type of the response content
//   - Schema: Data structure definition for the response
//   - Example: Example response data
type ResponseInfo struct {
	Description string      `json:"description"`
	ContentType string      `json:"content_type"`
	Schema      *Schema     `json:"schema,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// NewDocumentationGenerator creates a new documentation generator with the given configuration.
// It initializes the generator with empty structures and returns a ready-to-use generator
// for creating comprehensive API documentation.
//
// Parameters:
//   - config: Configuration settings for documentation generation
//
// Returns:
//   - *DocumentationGenerator: Initialized documentation generator
//
// Example:
//
//	config := &docs.Config{
//	    SourcePath: "./internal",
//	    OutputPath: "./docs/generated",
//	    Title:      "Keplor Core API",
//	}
//	generator := docs.NewDocumentationGenerator(config)
func NewDocumentationGenerator(config *Config) *DocumentationGenerator {
	return &DocumentationGenerator{
		config:     config,
		apiDocs:    &APIDocumentation{},
		components: make(map[string]*Component),
		endpoints:  make(map[string]*EndpointInfo),
	}
}

// Generate generates complete API documentation.
func (g *DocumentationGenerator) Generate() error {
	// Initialize API documentation
	g.apiDocs = &APIDocumentation{
		Info: &Info{
			Title:       g.config.Title,
			Description: g.config.Description,
			Version:     g.config.Version,
			BaseURL:     g.config.BaseURL,
		},
		Paths:       make(map[string]*Path),
		Components:  &Components{},
		GeneratedAt: time.Now().UTC(),
	}

	// Parse source code
	if err := g.parseSourceCode(); err != nil {
		return fmt.Errorf("failed to parse source code: %w", err)
	}

	// Extract components
	if err := g.extractComponents(); err != nil {
		return fmt.Errorf("failed to extract components: %w", err)
	}

	// Extract endpoints
	if err := g.extractEndpoints(); err != nil {
		return fmt.Errorf("failed to extract endpoints: %w", err)
	}

	// Generate documentation files
	if err := g.generateFiles(); err != nil {
		return fmt.Errorf("failed to generate files: %w", err)
	}

	return nil
}

// parseSourceCode parses Go source files to extract documentation.
func (g *DocumentationGenerator) parseSourceCode() error {
	return filepath.Walk(g.config.SourcePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-Go files
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Skip test files unless configured to include them
		if strings.HasSuffix(path, "_test.go") && !g.config.IncludeTests {
			return nil
		}

		// Parse the file
		fset := token.NewFileSet()
		node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("failed to parse %s: %w", path, err)
		}

		// Extract documentation from the file
		return g.extractFileDocumentation(node, path)
	})
}

// extractFileDocumentation extracts documentation from a parsed Go file.
func (g *DocumentationGenerator) extractFileDocumentation(node *ast.File, filePath string) error {
	// Extract package documentation
	if node.Doc != nil {
		g.extractPackageDocumentation(node.Doc.Text(), filePath)
	}

	// Extract struct and function documentation
	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if err := g.extractGenDeclDocumentation(d, filePath); err != nil {
				return err
			}
		case *ast.FuncDecl:
			if err := g.extractFuncDeclDocumentation(d, filePath); err != nil {
				return err
			}
		}
	}

	return nil
}

// extractPackageDocumentation extracts package-level documentation.
func (g *DocumentationGenerator) extractPackageDocumentation(doc string, filePath string) {
	// Extract package description and metadata
	lines := strings.Split(doc, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Package ") {
			// Extract package description
			parts := strings.SplitN(line, " ", 3)
			if len(parts) >= 3 {
				g.addComponent(&Component{
					Name:        parts[1],
					Type:        "package",
					Description: parts[2],
				})
			}
		}
	}
}

// extractGenDeclDocumentation extracts documentation from general declarations.
func (g *DocumentationGenerator) extractGenDeclDocumentation(decl *ast.GenDecl, filePath string) error {
	for _, spec := range decl.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if err := g.extractTypeSpecDocumentation(s, decl.Doc, filePath); err != nil {
				return err
			}
		case *ast.ValueSpec:
			if err := g.extractValueSpecDocumentation(s, decl.Doc, filePath); err != nil {
				return err
			}
		}
	}
	return nil
}

// extractTypeSpecDocumentation extracts documentation from type specifications.
func (g *DocumentationGenerator) extractTypeSpecDocumentation(spec *ast.TypeSpec, doc *ast.CommentGroup, filePath string) error {
	description := ""
	if doc != nil {
		description = strings.TrimSpace(doc.Text())
	}

	component := &Component{
		Name:        spec.Name.Name,
		Type:        "type",
		Description: description,
	}

	// Extract struct documentation
	if structType, ok := spec.Type.(*ast.StructType); ok {
		component.Schema = g.extractStructSchema(structType)
	}

	g.addComponent(component)
	return nil
}

// extractStructSchema extracts JSON schema from a struct type.
func (g *DocumentationGenerator) extractStructSchema(structType *ast.StructType) *Schema {
	schema := &Schema{
		Type:       "object",
		Properties: make(map[string]*Schema),
	}

	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			continue // Embedded field
		}

		fieldName := field.Names[0].Name
		fieldSchema := g.extractFieldSchema(field)

		// Extract JSON tag
		if field.Tag != nil {
			jsonTag := reflect.StructTag(strings.Trim(field.Tag.Value, "`")).Get("json")
			if jsonTag != "" && jsonTag != "-" {
				parts := strings.Split(jsonTag, ",")
				fieldName = parts[0]
			}
		}

		schema.Properties[fieldName] = fieldSchema

		// Check if field is required
		if field.Tag != nil {
			validateTag := reflect.StructTag(strings.Trim(field.Tag.Value, "`")).Get("validate")
			if strings.Contains(validateTag, "required") {
				schema.Required = append(schema.Required, fieldName)
			}
		}
	}

	return schema
}

// extractFieldSchema extracts schema from a struct field.
func (g *DocumentationGenerator) extractFieldSchema(field *ast.Field) *Schema {
	schema := &Schema{}

	// Extract field type
	switch t := field.Type.(type) {
	case *ast.Ident:
		schema.Type = g.getGoTypeToJSONType(t.Name)
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			schema.Type = g.getGoTypeToJSONType(ident.Name)
		}
	case *ast.ArrayType:
		schema.Type = "array"
		if ident, ok := t.Elt.(*ast.Ident); ok {
			schema.Items = &Schema{
				Type: g.getGoTypeToJSONType(ident.Name),
			}
		}
	}

	// Extract field description from comments
	if field.Doc != nil {
		schema.Description = strings.TrimSpace(field.Doc.Text())
	}

	return schema
}

// extractValidationRules extracts validation rules from a validate tag.
func (g *DocumentationGenerator) extractValidationRules(validateTag string) *Validation {
	validation := &Validation{}

	rules := strings.Split(validateTag, ",")
	for _, rule := range rules {
		rule = strings.TrimSpace(rule)
		switch {
		case rule == "required":
			validation.Required = true
		case strings.HasPrefix(rule, "min="):
			if min, err := parseIntParam(rule); err == nil {
				validation.MinLength = &min
			}
		case strings.HasPrefix(rule, "max="):
			if max, err := parseIntParam(rule); err == nil {
				validation.MaxLength = &max
			}
		case strings.HasPrefix(rule, "oneof="):
			validation.Enum = strings.Split(strings.TrimPrefix(rule, "oneof="), " ")
		case rule == "email":
			validation.Format = "email"
		case rule == "uuid":
			validation.Format = "uuid"
		}
	}

	return validation
}

// getGoTypeToJSONType converts Go types to JSON schema types.
func (g *DocumentationGenerator) getGoTypeToJSONType(goType string) string {
	switch goType {
	case "string":
		return "string"
	case "int", "int8", "int16", "int32", "int64":
		return "integer"
	case "uint", "uint8", "uint16", "uint32", "uint64":
		return "integer"
	case "float32", "float64":
		return "number"
	case "bool":
		return "boolean"
	case "time.Time":
		return "string"
	default:
		return "object"
	}
}

// extractFuncDeclDocumentation extracts documentation from function declarations.
func (g *DocumentationGenerator) extractFuncDeclDocumentation(decl *ast.FuncDecl, filePath string) error {
	// Extract HTTP handler functions
	if strings.HasSuffix(decl.Name.Name, "Handler") ||
		strings.HasSuffix(decl.Name.Name, "Register") ||
		strings.HasSuffix(decl.Name.Name, "Login") ||
		strings.HasSuffix(decl.Name.Name, "VerifyEmail") ||
		strings.HasSuffix(decl.Name.Name, "ForgotPassword") ||
		strings.HasSuffix(decl.Name.Name, "ResetPassword") ||
		strings.HasSuffix(decl.Name.Name, "UpdateUser") ||
		strings.HasSuffix(decl.Name.Name, "DeleteAccount") ||
		strings.HasSuffix(decl.Name.Name, "GenerateToken") ||
		strings.HasSuffix(decl.Name.Name, "ValidateToken") ||
		strings.HasSuffix(decl.Name.Name, "SendEmail") ||
		strings.HasSuffix(decl.Name.Name, "Health") {
		return g.extractHandlerDocumentation(decl, filePath)
	}

	return nil
}

// extractHandlerDocumentation extracts documentation from HTTP handlers.
func (g *DocumentationGenerator) extractHandlerDocumentation(decl *ast.FuncDecl, filePath string) error {
	description := ""
	if decl.Doc != nil {
		description = strings.TrimSpace(decl.Doc.Text())
	}

	// Extract endpoint information from function name and comments
	endpoint := g.extractEndpointFromFunction(decl.Name.Name, description)
	if endpoint == "" {
		return nil // Not an HTTP endpoint
	}

	// Extract HTTP method
	method := g.extractHTTPMethodFromFunction(decl.Name.Name, description)
	if method == "" {
		method = "POST" // Default method for most handlers
	}

	// Create endpoint info
	endpointInfo := &EndpointInfo{
		Path:        endpoint,
		Method:      method,
		Summary:     g.extractSummaryFromComments(description),
		Description: description,
		Tags:        g.extractTagsFromComments(description),
		Auth:        g.requiresAuth(decl.Name.Name, endpoint),
		Responses:   make(map[string]*ResponseInfo),
	}

	// Extract request/response types
	g.extractRequestResponseTypes(decl, endpointInfo)

	// Add to endpoints map
	key := fmt.Sprintf("%s %s", method, endpoint)
	g.endpoints[key] = endpointInfo

	// Create or update path documentation
	path, exists := g.apiDocs.Paths[endpoint]
	if !exists {
		path = &Path{
			Methods: make(map[string]*Method),
		}
		g.apiDocs.Paths[endpoint] = path
	}

	// Create method documentation
	methodDoc := &Method{
		Summary:     endpointInfo.Summary,
		Description: description,
		Responses:   make(map[string]*Response),
		Tags:        endpointInfo.Tags,
	}

	// Extract request/response types for OpenAPI
	g.extractRequestResponseTypesForOpenAPI(decl, methodDoc)

	path.Methods[method] = methodDoc

	return nil
}

// extractEndpointFromFunction extracts endpoint path from function name and comments.
func (g *DocumentationGenerator) extractEndpointFromFunction(funcName, comments string) string {
	// Map function names to endpoints
	endpointMap := map[string]string{
		"Register":            "/api/v1/auth/register",
		"Login":               "/api/v1/auth/login",
		"VerifyEmail":         "/api/v1/auth/verify-email",
		"ForgotPassword":      "/api/v1/auth/forgot-password",
		"ResetPassword":       "/api/v1/auth/reset-password",
		"UpdateUser":          "/api/v1/auth/update",
		"DeleteAccount":       "/api/v1/auth/delete",
		"GenerateToken":       "/api/v1/tokens/generate",
		"ValidateToken":       "/api/v1/tokens/validate",
		"SendEmail":           "/api/v1/email/send",
		"HealthHandler":       "/api/v1/health",
		"SimpleHealthHandler": "/api/v1/health/simple",
		"ReadinessHandler":    "/api/v1/health/readiness",
	}

	if endpoint, exists := endpointMap[funcName]; exists {
		return endpoint
	}

	// Look for @endpoint or similar patterns in comments
	re := regexp.MustCompile(`@endpoint\s+([^\s]+)`)
	matches := re.FindStringSubmatch(comments)
	if len(matches) > 1 {
		return matches[1]
	}

	// Look for common patterns in comments
	re = regexp.MustCompile(`(?:GET|POST|PUT|DELETE|PATCH)\s+([^\s]+)`)
	matches = re.FindStringSubmatch(comments)
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}

// extractHTTPMethodFromFunction extracts HTTP method from function name and comments.
func (g *DocumentationGenerator) extractHTTPMethodFromFunction(funcName, comments string) string {
	// Map function names to HTTP methods
	methodMap := map[string]string{
		"Register":            "POST",
		"Login":               "POST",
		"VerifyEmail":         "POST",
		"ForgotPassword":      "POST",
		"ResetPassword":       "POST",
		"UpdateUser":          "PUT",
		"DeleteAccount":       "DELETE",
		"GenerateToken":       "POST",
		"ValidateToken":       "POST",
		"SendEmail":           "POST",
		"HealthHandler":       "GET",
		"SimpleHealthHandler": "GET",
		"ReadinessHandler":    "GET",
	}

	if method, exists := methodMap[funcName]; exists {
		return method
	}

	// Look for HTTP methods in comments
	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH"}
	for _, method := range methods {
		if strings.Contains(strings.ToUpper(comments), method) {
			return method
		}
	}
	return ""
}

// requiresAuth determines if an endpoint requires authentication.
func (g *DocumentationGenerator) requiresAuth(funcName, endpoint string) bool {
	// Public endpoints that don't require authentication
	publicEndpoints := []string{
		"/api/v1/auth/register",
		"/api/v1/auth/login",
		"/api/v1/auth/verify-email",
		"/api/v1/auth/forgot-password",
		"/api/v1/auth/reset-password",
		"/api/v1/health",
		"/api/v1/health/simple",
		"/api/v1/health/readiness",
	}

	for _, publicEndpoint := range publicEndpoints {
		if endpoint == publicEndpoint {
			return false
		}
	}

	return true
}

// extractSummaryFromComments extracts summary from comments.
func (g *DocumentationGenerator) extractSummaryFromComments(comments string) string {
	lines := strings.Split(comments, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "@") && !strings.HasPrefix(line, "//") {
			return line
		}
	}
	return ""
}

// extractTagsFromComments extracts tags from comments.
func (g *DocumentationGenerator) extractTagsFromComments(comments string) []string {
	var tags []string
	re := regexp.MustCompile(`@tag\s+([^\s]+)`)
	matches := re.FindAllStringSubmatch(comments, -1)
	for _, match := range matches {
		if len(match) > 1 {
			tags = append(tags, match[1])
		}
	}
	return tags
}

// extractRequestResponseTypes extracts request and response types from function signature.
func (g *DocumentationGenerator) extractRequestResponseTypes(decl *ast.FuncDecl, endpointInfo *EndpointInfo) {
	// Extract request body type
	if decl.Type.Params != nil && len(decl.Type.Params.List) > 1 {
		// Second parameter is usually the request body
		if param := decl.Type.Params.List[1]; len(param.Names) > 0 {
			if starExpr, ok := param.Type.(*ast.StarExpr); ok {
				if ident, ok := starExpr.X.(*ast.Ident); ok {
					endpointInfo.Request = &RequestInfo{
						ContentType: "application/json",
						Schema: &Schema{
							Ref: "#/components/schemas/" + ident.Name,
						},
					}
				}
			}
		}
	}

	// Extract response types
	if decl.Type.Results != nil && len(decl.Type.Results.List) > 0 {
		// First result is usually the response
		if result := decl.Type.Results.List[0]; len(result.Names) > 0 {
			if starExpr, ok := result.Type.(*ast.StarExpr); ok {
				if ident, ok := starExpr.X.(*ast.Ident); ok {
					endpointInfo.Responses["200"] = &ResponseInfo{
						Description: "Success",
						ContentType: "application/json",
						Schema: &Schema{
							Ref: "#/components/schemas/" + ident.Name,
						},
					}
				}
			}
		}
	}
}

// extractRequestResponseTypesForOpenAPI extracts request and response types for OpenAPI format.
func (g *DocumentationGenerator) extractRequestResponseTypesForOpenAPI(decl *ast.FuncDecl, methodDoc *Method) {
	// Extract request body type
	if decl.Type.Params != nil && len(decl.Type.Params.List) > 1 {
		// Second parameter is usually the request body
		if param := decl.Type.Params.List[1]; len(param.Names) > 0 {
			if starExpr, ok := param.Type.(*ast.StarExpr); ok {
				if ident, ok := starExpr.X.(*ast.Ident); ok {
					methodDoc.RequestBody = &RequestBody{
						Required: true,
						Content: map[string]*MediaType{
							"application/json": {
								Schema: &Schema{
									Ref: "#/components/schemas/" + ident.Name,
								},
							},
						},
					}
				}
			}
		}
	}

	// Extract response types
	if decl.Type.Results != nil && len(decl.Type.Results.List) > 0 {
		// First result is usually the response
		if result := decl.Type.Results.List[0]; len(result.Names) > 0 {
			if starExpr, ok := result.Type.(*ast.StarExpr); ok {
				if ident, ok := starExpr.X.(*ast.Ident); ok {
					methodDoc.Responses["200"] = &Response{
						Description: "Success",
						Content: map[string]*MediaType{
							"application/json": {
								Schema: &Schema{
									Ref: "#/components/schemas/" + ident.Name,
								},
							},
						},
					}
				}
			}
		}
	}
}

// extractComponents extracts reusable components from the codebase.
func (g *DocumentationGenerator) extractComponents() error {
	g.apiDocs.Components = &Components{
		Schemas: make(map[string]*Schema),
	}

	for name, component := range g.components {
		if component.Schema != nil {
			g.apiDocs.Components.Schemas[name] = component.Schema
		}
	}

	return nil
}

// extractEndpoints extracts API endpoints from the codebase.
func (g *DocumentationGenerator) extractEndpoints() error {
	// Convert endpoints map to slice for documentation
	for _, endpoint := range g.endpoints {
		g.apiDocs.Endpoints = append(g.apiDocs.Endpoints, endpoint)
	}
	return nil
}

// generateFiles generates documentation files.
func (g *DocumentationGenerator) generateFiles() error {
	// Generate OpenAPI JSON
	if err := g.generateOpenAPIJSON(); err != nil {
		return err
	}
	if err := g.generateOpenAPIYAML(); err != nil {
		return err
	}

	// Generate Markdown documentation
	if err := g.generateMarkdownDocs(); err != nil {
		return err
	}

	// Generate HTML documentation
	if err := g.generateHTMLDocs(); err != nil {
		return err
	}

	// Generate Frontend API Client
	if err := g.generateFrontendAPIClient(); err != nil {
		return err
	}

	// Generate Backend Integration Guide
	if err := g.generateBackendIntegrationGuide(); err != nil {
		return err
	}

	return nil
}

// generateOpenAPIJSON generates OpenAPI JSON specification.
func (g *DocumentationGenerator) generateOpenAPIJSON() error {
	outputPath := filepath.Join(g.config.OutputPath, "openapi.json")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create openapi.json: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(g.apiDocs); err != nil {
		return fmt.Errorf("failed to encode openapi.json: %w", err)
	}

	return nil
}

// generateOpenAPIYAML generates OpenAPI YAML specification.
func (g *DocumentationGenerator) generateOpenAPIYAML() error {
	outputPath := filepath.Join(g.config.OutputPath, "openapi.yaml")
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create openapi.yaml: %w", err)
	}
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	defer encoder.Close()

	if err := encoder.Encode(g.apiDocs); err != nil {
		return fmt.Errorf("failed to encode openapi.yaml: %w", err)
	}

	return nil
}

// generateMarkdownDocs generates Markdown documentation.
func (g *DocumentationGenerator) generateMarkdownDocs() error {
	outputPath := filepath.Join(g.config.OutputPath, "README.md")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create README.md: %w", err)
	}
	defer file.Close()

	// Use template to generate Markdown
	tmpl := template.Must(template.New("markdown").Parse(MarkdownTemplate))

	if err := tmpl.Execute(file, g.apiDocs); err != nil {
		return fmt.Errorf("failed to execute markdown template: %w", err)
	}

	return nil
}

// generateHTMLDocs generates HTML documentation.
func (g *DocumentationGenerator) generateHTMLDocs() error {
	outputPath := filepath.Join(g.config.OutputPath, "index.html")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create index.html: %w", err)
	}
	defer file.Close()

	// Use template to generate HTML
	tmpl := template.Must(template.New("html").Parse(HTMLTemplate))

	if err := tmpl.Execute(file, g.apiDocs); err != nil {
		return fmt.Errorf("failed to execute html template: %w", err)
	}

	return nil
}

// generateFrontendAPIClient generates a frontend API client.
func (g *DocumentationGenerator) generateFrontendAPIClient() error {
	outputPath := filepath.Join(g.config.OutputPath, "api-client.js")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create api-client.js: %w", err)
	}
	defer file.Close()

	// Use template to generate JavaScript API client
	tmpl := template.Must(template.New("javascript").Parse(JavaScriptAPIClientTemplate))

	if err := tmpl.Execute(file, g.apiDocs); err != nil {
		return fmt.Errorf("failed to execute javascript template: %w", err)
	}

	return nil
}

// generateBackendIntegrationGuide generates a backend integration guide.
func (g *DocumentationGenerator) generateBackendIntegrationGuide() error {
	outputPath := filepath.Join(g.config.OutputPath, "backend-integration.md")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create backend-integration.md: %w", err)
	}
	defer file.Close()

	// Use template to generate backend integration guide
	tmpl := template.Must(template.New("backend").Parse(BackendIntegrationTemplate))

	if err := tmpl.Execute(file, g.apiDocs); err != nil {
		return fmt.Errorf("failed to execute backend template: %w", err)
	}

	return nil
}

// addComponent adds a component to the documentation.
func (g *DocumentationGenerator) addComponent(component *Component) {
	g.components[component.Name] = component
}

// parseIntParam parses an integer parameter from a validation rule string.
// It extracts the numeric value from rules like "min=8" or "max=64".
//
// Parameters:
//   - rule: Validation rule string in format "key=value"
//
// Returns:
//   - int: Parsed integer value
//   - error: Error if parsing fails or format is invalid
//
// Example:
//
//	value, err := parseIntParam("min=8")
//	// Returns: 8, nil
//
// Error conditions:
//   - Invalid format: If rule doesn't contain "="
//   - Parse error: If value cannot be converted to integer
func parseIntParam(rule string) (int, error) {
	parts := strings.Split(rule, "=")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid parameter format")
	}
	return strconv.Atoi(parts[1])
}

// extractValueSpecDocumentation extracts documentation from value specifications.
func (g *DocumentationGenerator) extractValueSpecDocumentation(spec *ast.ValueSpec, doc *ast.CommentGroup, filePath string) error {
	// Handle constants and variables
	description := ""
	if doc != nil {
		description = strings.TrimSpace(doc.Text())
	}

	for _, name := range spec.Names {
		g.addComponent(&Component{
			Name:        name.Name,
			Type:        "value",
			Description: description,
		})
	}

	return nil
}
