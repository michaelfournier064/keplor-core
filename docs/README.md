# Keplor Core API Documentation Generator

This directory contains the automatic API documentation generator for the Keplor Core project. The generator parses Go source code and generates comprehensive API documentation in multiple formats.

## Features

- **Automatic Endpoint Discovery**: Scans Go source files to find HTTP handlers and extract endpoint information
- **Multiple Output Formats**: Generates documentation in OpenAPI JSON, Markdown, HTML, and JavaScript API client
- **Comprehensive Coverage**: Includes authentication, request/response schemas, examples, and integration guides
- **Frontend & Backend Ready**: Provides both frontend API client and backend integration examples

## Generated Documentation

The generator creates the following files in the `docs/output/` directory:

### 📄 `openapi.json`
OpenAPI 3.0 specification that can be imported into tools like:
- Swagger UI
- Postman
- Insomnia
- API documentation platforms

### 📄 `README.md`
Comprehensive Markdown documentation with:
- Quick start guide
- Authentication information
- Complete endpoint reference
- Data model documentation

### 📄 `index.html`
Beautiful HTML documentation with:
- Modern, responsive design
- Interactive navigation
- Syntax-highlighted code examples
- Mobile-friendly layout

### 📄 `api-client.js`
JavaScript API client with:
- Complete authentication handling
- All endpoint methods
- Error handling
- Browser and Node.js support
- Usage examples

### 📄 `backend-integration.md`
Backend integration guide with:
- Authentication examples
- Code samples in Go, Python, and Node.js
- Best practices
- Error handling guidelines
- Testing recommendations

## Usage

### Generate Documentation

```bash
# Using Make (recommended)
make docs

# Or directly with Go
go run ./cmd/docs

# Or build and run
go build ./cmd/docs
./docs.exe
```

### Command Line Options

```bash
go run ./cmd/docs -help
```

Available options:
- `-source`: Source directory to scan (default: ".")
- `-output`: Output directory (default: "./docs/output")
- `-title`: API title (default: "Keplor Core API")
- `-description`: API description
- `-version`: API version (default: "1.0.0")
- `-base-url`: Base URL for the API (default: "http://localhost:8080")
- `-examples`: Include examples (default: true)
- `-tests`: Include test files (default: false)

### Example Usage

```bash
# Generate documentation for production API
go run ./cmd/docs \
  -title="Keplor Core API" \
  -description="Production API for Keplor Core services" \
  -version="2.1.0" \
  -base-url="https://api.keplor.com" \
  -output="./docs/production"

# Generate documentation including test files
go run ./cmd/docs -tests=true
```

## Viewing Documentation

### HTML Documentation
Open `docs/output/index.html` in your web browser for the interactive HTML documentation.

### Markdown Documentation
View `docs/output/README.md` in any Markdown viewer or editor.

### OpenAPI Specification
Import `docs/output/openapi.json` into:
- [Swagger UI](https://swagger.io/tools/swagger-ui/)
- [Postman](https://www.postman.com/)
- [Insomnia](https://insomnia.rest/)
- [Redoc](https://github.com/Redocly/redoc)

## Using the JavaScript API Client

```javascript
// Include the generated API client
import KeplorAPI from './docs/output/api-client.js';

// Create API instance
const api = new KeplorAPI('https://api.keplor.com');

// Register a new user
try {
    const result = await api.auth.register({
        email: 'user@example.com',
        username: 'username123',
        password: 'securepassword123',
        theme: 'dark'
    });
    console.log('Registration successful:', result);
} catch (error) {
    console.error('Registration failed:', error);
}

// Login
try {
    const result = await api.auth.login({
        identifier: 'user@example.com',
        password: 'securepassword123'
    });
    console.log('Login successful:', result);
} catch (error) {
    console.error('Login failed:', error);
}
```

## Customization

### Adding New Endpoints

The generator automatically detects HTTP handlers by looking for functions with specific naming patterns:
- Functions ending with `Handler`
- Functions named `Register`, `Login`, `VerifyEmail`, etc.
- Functions in handler packages

To add a new endpoint:

1. Create a handler function with appropriate naming
2. Add proper Go documentation comments
3. Include request/response DTOs
4. Run the documentation generator

### Modifying Templates

The templates are defined in `docs/templates.go`. You can modify:
- `MarkdownTemplate`: Markdown output format
- `HTMLTemplate`: HTML documentation layout
- `JavaScriptAPIClientTemplate`: JavaScript client code
- `BackendIntegrationTemplate`: Backend integration guide

### Adding Custom Endpoints

To add custom endpoint mapping, modify the `extractEndpointFromFunction` method in `docs/generator.go`:

```go
endpointMap := map[string]string{
    "YourNewHandler": "/api/v1/your-endpoint",
    // ... existing mappings
}
```

## Integration with CI/CD

Add documentation generation to your CI/CD pipeline:

```yaml
# GitHub Actions example
- name: Generate API Documentation
  run: |
    go run ./cmd/docs -output=./docs/generated
    # Optionally commit the generated docs
    git add docs/generated/
    git commit -m "Update API documentation" || true
```

## Troubleshooting

### Common Issues

1. **No endpoints found**: Ensure your handler functions follow the naming conventions
2. **Build errors**: Check that all Go files compile correctly
3. **Template errors**: Verify that backticks and special characters are properly escaped
4. **Missing output**: Ensure the output directory exists and is writable

### Debug Mode

To see more detailed output, you can modify the generator to include debug logging:

```go
// Add to generator.go
fmt.Printf("Processing file: %s\n", filePath)
fmt.Printf("Found endpoint: %s %s\n", method, endpoint)
```

## Contributing

When adding new features to the API:

1. Update the handler functions with proper documentation
2. Add corresponding DTOs with validation tags
3. Run the documentation generator
4. Review the generated documentation
5. Update this README if needed

## License

This documentation generator is part of the Keplor Core project and follows the same license terms. 