// Package docs provides templates for documentation generation in the Keplor Core API.
// It includes HTML, Markdown, and JavaScript templates for generating comprehensive API documentation.
//
// The package is organized into the following components:
//   - HTML templates: Complete HTML documentation with styling
//   - Markdown templates: Markdown documentation for text-based formats
//   - JavaScript templates: Frontend API client generation
//   - Backend templates: Integration guide generation
//
// Example usage:
//
//	template := docs.MarkdownTemplate
//	// Use template with documentation data to generate markdown docs
//
// Dependencies:
//   - text/template: Template parsing and execution
//   - time: Time formatting for generation timestamps
package docs

// MarkdownTemplate is the template for generating Markdown documentation.
const MarkdownTemplate = `# {{.Info.Title}}

{{.Info.Description}}

**Version:** {{.Info.Version}}  
**Base URL:** {{.Info.BaseURL}}  
**Generated:** {{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}}

## Quick Start

### Authentication
All authenticated endpoints require a Bearer token in the Authorization header:
` + "`" + `
Authorization: Bearer <your-jwt-token>
` + "`" + `

### Base URL
` + "`" + `
{{.Info.BaseURL}}
` + "`" + `

## Endpoints

{{range .Endpoints}}
### {{.Method}} {{.Path}}

{{.Description}}

{{if .Auth}}
**🔒 Authentication Required**
{{else}}
**🌐 Public Endpoint**
{{end}}

{{if .Request}}
**Request Body:**
` + "`" + `json
{
  "content_type": "{{.Request.ContentType}}"
}
` + "`" + `
{{end}}

**Responses:**
{{range $code, $response := .Responses}}
- **{{$code}}**: {{$response.Description}}
  - Content-Type: {{$response.ContentType}}
{{end}}

---
{{end}}

## Data Models

{{range $name, $schema := .Components.Schemas}}
### {{$name}}

{{$schema.Description}}

**Type:** {{$schema.Type}}

{{if $schema.Properties}}
**Properties:**
{{range $propName, $propSchema := $schema.Properties}}
- ` + "`" + `{{$propName}}` + "`" + ` ({{$propSchema.Type}}) - {{$propSchema.Description}}
{{end}}
{{end}}

{{end}}
`

// HTMLTemplate is the template for generating HTML documentation.
const HTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Info.Title}} - API Documentation</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 0; background: #f8f9fa; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 40px 20px; border-radius: 10px; margin-bottom: 30px; }
        .endpoint { background: white; border: 1px solid #e9ecef; margin: 20px 0; padding: 25px; border-radius: 10px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .method { background: #f8f9fa; padding: 15px; margin: 15px 0; border-radius: 8px; border-left: 4px solid #007bff; }
        .method.GET { border-left-color: #28a745; }
        .method.POST { border-left-color: #007bff; }
        .method.PUT { border-left-color: #ffc107; }
        .method.DELETE { border-left-color: #dc3545; }
        .auth-badge { display: inline-block; padding: 4px 8px; border-radius: 4px; font-size: 12px; font-weight: bold; margin-left: 10px; }
        .auth-required { background: #dc3545; color: white; }
        .auth-public { background: #28a745; color: white; }
        code { background: #f1f3f4; padding: 2px 6px; border-radius: 4px; font-family: 'Monaco', 'Menlo', monospace; }
        pre { background: #f8f9fa; padding: 15px; border-radius: 8px; overflow-x: auto; border: 1px solid #e9ecef; }
        .nav { background: white; padding: 20px; border-radius: 10px; margin-bottom: 30px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .nav a { color: #007bff; text-decoration: none; margin-right: 20px; }
        .nav a:hover { text-decoration: underline; }
        .endpoint-path { font-family: 'Monaco', 'Menlo', monospace; font-size: 16px; font-weight: bold; color: #495057; }
        .endpoint-method { display: inline-block; padding: 4px 12px; border-radius: 4px; font-weight: bold; margin-right: 10px; }
        .GET { background: #d4edda; color: #155724; }
        .POST { background: #cce7ff; color: #004085; }
        .PUT { background: #fff3cd; color: #856404; }
        .DELETE { background: #f8d7da; color: #721c24; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{.Info.Title}}</h1>
            <p>{{.Info.Description}}</p>
            <p><strong>Version:</strong> {{.Info.Version}} | <strong>Base URL:</strong> {{.Info.BaseURL}}</p>
            <p><small>Generated: {{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}}</small></p>
        </div>

        <div class="nav">
            <a href="#endpoints">Endpoints</a>
            <a href="#models">Data Models</a>
            <a href="#auth">Authentication</a>
            <a href="#examples">Examples</a>
        </div>

        <h2 id="endpoints">API Endpoints</h2>
        {{range .Endpoints}}
        <div class="endpoint">
            <div class="endpoint-method {{.Method}}">{{.Method}}</div>
            <span class="endpoint-path">{{.Path}}</span>
            {{if .Auth}}
            <span class="auth-badge auth-required">🔒 Auth Required</span>
            {{else}}
            <span class="auth-badge auth-public">🌐 Public</span>
            {{end}}
            
            <p>{{.Description}}</p>
            
            {{if .Request}}
            <h4>Request</h4>
            <p><strong>Content-Type:</strong> {{.Request.ContentType}}</p>
            {{if .Request.Schema}}
            <p><strong>Schema:</strong> {{.Request.Schema.Ref}}</p>
            {{end}}
            {{end}}
            
            <h4>Responses</h4>
            {{range $code, $response := .Responses}}
            <div class="method">
                <strong>{{$code}}:</strong> {{$response.Description}}<br>
                <strong>Content-Type:</strong> {{$response.ContentType}}
                {{if $response.Schema}}
                <br><strong>Schema:</strong> {{$response.Schema.Ref}}
                {{end}}
            </div>
            {{end}}
        </div>
        {{end}}

        <h2 id="models">Data Models</h2>
        {{range $name, $schema := .Components.Schemas}}
        <div class="endpoint">
            <h3>{{$name}}</h3>
            <p>{{$schema.Description}}</p>
            <p><strong>Type:</strong> {{$schema.Type}}</p>
            
            {{if $schema.Properties}}
            <h4>Properties</h4>
            <ul>
            {{range $propName, $propSchema := $schema.Properties}}
                <li><code>{{$propName}}</code> ({{$propSchema.Type}}) - {{$propSchema.Description}}</li>
            {{end}}
            </ul>
            {{end}}
        </div>
        {{end}}

        <h2 id="auth">Authentication</h2>
        <div class="endpoint">
            <p>Most endpoints require authentication using JWT tokens. Include the token in the Authorization header:</p>
            <pre><code>Authorization: Bearer &lt;your-jwt-token&gt;</code></pre>
            
            <h4>Public Endpoints</h4>
            <ul>
                <li>POST /api/v1/auth/register - User registration</li>
                <li>POST /api/v1/auth/login - User login</li>
                <li>POST /api/v1/auth/verify-email - Email verification</li>
                <li>POST /api/v1/auth/forgot-password - Password reset request</li>
                <li>POST /api/v1/auth/reset-password - Password reset</li>
                <li>GET /api/v1/health - Health check</li>
            </ul>
        </div>

        <h2 id="examples">Example Usage</h2>
        <div class="endpoint">
            <h4>User Registration</h4>
            <pre><code>POST {{.Info.BaseURL}}/api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "username": "username123",
  "password": "securepassword123",
  "theme": "dark"
}</code></pre>

            <h4>User Login</h4>
            <pre><code>POST {{.Info.BaseURL}}/api/v1/auth/login
Content-Type: application/json

{
  "identifier": "user@example.com",
  "password": "securepassword123"
}</code></pre>

            <h4>Authenticated Request</h4>
            <pre><code>PUT {{.Info.BaseURL}}/api/v1/auth/update
Authorization: Bearer &lt;your-jwt-token&gt;
Content-Type: application/json

{
  "email": "newemail@example.com",
  "theme": "light"
}</code></pre>
        </div>
    </div>
</body>
</html>
`

// JavaScriptAPIClientTemplate generates a JavaScript API client
const JavaScriptAPIClientTemplate = `/**
 * {{.Info.Title}} - JavaScript API Client
 * Generated on {{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}}
 * 
 * Usage:
 * const api = new KeplorAPI('{{.Info.BaseURL}}');
 * await api.auth.login({ identifier: 'user@example.com', password: 'password' });
 */

class KeplorAPI {
    constructor(baseURL = '{{.Info.BaseURL}}') {
        this.baseURL = baseURL;
        this.token = null;
    }

    // Set authentication token
    setToken(token) {
        this.token = token;
    }

    // Get authentication headers
    getAuthHeaders() {
        const headers = {
            'Content-Type': 'application/json',
        };
        
        if (this.token) {
            headers['Authorization'] = 'Bearer ' + this.token;
        }
        
        return headers;
    }

    // Make HTTP request
    async request(method, endpoint, data = null) {
        const url = this.baseURL + endpoint;
        const options = {
            method,
            headers: this.getAuthHeaders(),
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        try {
            const response = await fetch(url, options);
            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.message || 'HTTP ' + response.status);
            }

            return result;
        } catch (error) {
            console.error('API request failed:', error);
            throw error;
        }
    }

    // Authentication endpoints
    auth = {
        // Register a new user
        register: async (data) => {
            return await this.request('POST', '/api/v1/auth/register', data);
        },

        // Login user
        login: async (data) => {
            const result = await this.request('POST', '/api/v1/auth/login', data);
            if (result.data && result.data.token) {
                this.setToken(result.data.token);
            }
            return result;
        },

        // Verify email
        verifyEmail: async (data) => {
            return await this.request('POST', '/api/v1/auth/verify-email', data);
        },

        // Forgot password
        forgotPassword: async (data) => {
            return await this.request('POST', '/api/v1/auth/forgot-password', data);
        },

        // Reset password
        resetPassword: async (data) => {
            return await this.request('POST', '/api/v1/auth/reset-password', data);
        },

        // Update user profile
        updateUser: async (data) => {
            return await this.request('PUT', '/api/v1/auth/update', data);
        },

        // Delete account
        deleteAccount: async (data) => {
            return await this.request('DELETE', '/api/v1/auth/delete', data);
        },

        // Logout (clear token)
        logout: () => {
            this.token = null;
        }
    };

    // Token management
    tokens = {
        // Generate new token
        generate: async (data) => {
            return await this.request('POST', '/api/v1/tokens/generate', data);
        },

        // Validate token
        validate: async (data) => {
            return await this.request('POST', '/api/v1/tokens/validate', data);
        }
    };

    // Email operations
    email = {
        // Send email
        send: async (data) => {
            return await this.request('POST', '/api/v1/email/send', data);
        }
    };

    // Health checks
    health = {
        // Get health status
        check: async () => {
            return await this.request('GET', '/api/v1/health');
        },

        // Simple health check
        simple: async () => {
            return await this.request('GET', '/api/v1/health/simple');
        },

        // Readiness check
        readiness: async () => {
            return await this.request('GET', '/api/v1/health/readiness');
        }
    };
}

// Export for different environments
if (typeof module !== 'undefined' && module.exports) {
    // Node.js
    module.exports = KeplorAPI;
} else if (typeof window !== 'undefined') {
    // Browser
    window.KeplorAPI = KeplorAPI;
}

// Example usage:
/*
const api = new KeplorAPI('{{.Info.BaseURL}}');

// Register a new user
try {
    const registerResult = await api.auth.register({
        email: 'user@example.com',
        username: 'username123',
        password: 'securepassword123',
        theme: 'dark'
    });
    console.log('Registration successful:', registerResult);
} catch (error) {
    console.error('Registration failed:', error);
}

// Login
try {
    const loginResult = await api.auth.login({
        identifier: 'user@example.com',
        password: 'securepassword123'
    });
    console.log('Login successful:', loginResult);
} catch (error) {
    console.error('Login failed:', error);
}

// Update user profile (requires authentication)
try {
    const updateResult = await api.auth.updateUser({
        email: 'newemail@example.com',
        theme: 'light'
    });
    console.log('Update successful:', updateResult);
} catch (error) {
    console.error('Update failed:', error);
}
*/
`

// BackendIntegrationTemplate generates a backend integration guide
const BackendIntegrationTemplate = `# {{.Info.Title}} - Backend Integration Guide

{{.Info.Description}}

**Version:** {{.Info.Version}}  
**Base URL:** {{.Info.BaseURL}}  
**Generated:** {{.GeneratedAt.Format "2006-01-02 15:04:05 UTC"}}

## Overview

This guide provides comprehensive information for integrating with the {{.Info.Title}} API from backend applications. The API follows RESTful principles and uses JSON for data exchange.

## Authentication

### JWT Token Authentication

Most endpoints require authentication using JWT tokens. Include the token in the Authorization header:

` + "`" + `
Authorization: Bearer <your-jwt-token>
` + "`" + `

### Public Endpoints

The following endpoints do not require authentication:

{{range .Endpoints}}
{{if not .Auth}}
- **{{.Method}}** {{.Path}} - {{.Summary}}
{{end}}
{{end}}

## API Endpoints

{{range .Endpoints}}
### {{.Method}} {{.Path}}

{{.Description}}

{{if .Auth}}
**Authentication:** Required
{{else}}
**Authentication:** Not required
{{end}}

{{if .Request}}
#### Request

**Content-Type:** {{.Request.ContentType}}

{{if .Request.Schema}}
**Schema:** {{.Request.Schema.Ref}}
{{end}}

**Example:**
` + "`" + `json
{
  // Request body example would go here
}
` + "`" + `
{{end}}

#### Responses

{{range $code, $response := .Responses}}
**{{$code}} - {{$response.Description}}**

**Content-Type:** {{$response.ContentType}}

{{if $response.Schema}}
**Schema:** {{$response.Schema.Ref}}
{{end}}

**Example:**
` + "`" + `json
{
  // Response example would go here
}
` + "`" + `

{{end}}

---
{{end}}

## Data Models

{{range $name, $schema := .Components.Schemas}}
### {{$name}}

{{$schema.Description}}

**Type:** {{$schema.Type}}

{{if $schema.Properties}}
**Properties:**
{{range $propName, $propSchema := $schema.Properties}}
- ` + "`" + `{{$propName}}` + "`" + ` ({{$propSchema.Type}}) - {{$propSchema.Description}}
{{end}}
{{end}}

{{end}}

## Error Handling

The API uses standard HTTP status codes and returns error responses in the following format:

` + "`" + `json
{
  "success": false,
  "message": "Error description",
  "errors": [
    {
      "field": "field_name",
      "message": "Field-specific error message",
      "code": "ERROR_CODE"
    }
  ]
}
` + "`" + `

### Common Status Codes

- **200** - Success
- **201** - Created
- **400** - Bad Request (validation errors)
- **401** - Unauthorized (missing or invalid token)
- **403** - Forbidden (insufficient permissions)
- **404** - Not Found
- **409** - Conflict (resource already exists)
- **422** - Unprocessable Entity
- **429** - Too Many Requests (rate limiting)
- **500** - Internal Server Error

## Rate Limiting

The API implements rate limiting to prevent abuse. Limits are applied per IP address:

- **100 requests per minute** for most endpoints
- **10 requests per minute** for authentication endpoints

When rate limited, the API returns a 429 status code with a Retry-After header.

## Integration Examples

### Go (using standard library)

` + "`" + `go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

// KeplorAPI represents a client for interacting with the Keplor Core API.
// It provides methods for making authenticated HTTP requests to the API endpoints.
type KeplorAPI struct {
	BaseURL string // Base URL for the API (e.g., "http://localhost:8080")
	Token   string // JWT token for authentication
}

// NewKeplorAPI creates a new KeplorAPI client with the specified base URL.
// It initializes the API client for making HTTP requests to the Keplor Core API.
//
// Parameters:
//   - baseURL: The base URL for the API (e.g., "http://localhost:8080")
//
// Returns:
//   - *KeplorAPI: Initialized API client
//
// Example:
//
//	api := NewKeplorAPI("http://localhost:8080")
//	api.SetToken("your-jwt-token")
func NewKeplorAPI(baseURL string) *KeplorAPI {
	return &KeplorAPI{BaseURL: baseURL}
}

// SetToken sets the JWT token for API authentication.
// This token will be included in the Authorization header for subsequent requests.
//
// Parameters:
//   - token: JWT token for authentication
func (api *KeplorAPI) SetToken(token string) {
	api.Token = token
}

// request makes an HTTP request to the API with the specified method and endpoint.
// It handles JSON serialization, authentication headers, and response processing.
//
// Parameters:
//   - method: HTTP method (GET, POST, PUT, DELETE, etc.)
//   - endpoint: API endpoint path
//   - data: Request body data (optional)
//
// Returns:
//   - []byte: Response body as bytes
//   - error: Error if request fails
func (api *KeplorAPI) request(method, endpoint string, data interface{}) ([]byte, error) {
    url := api.BaseURL + endpoint
    
    var body []byte
    var err error
    if data != nil {
        body, err = json.Marshal(data)
        if err != nil {
            return nil, err
        }
    }
    
    req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("Content-Type", "application/json")
    if api.Token != "" {
        req.Header.Set("Authorization", "Bearer "+api.Token)
    }
    
    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    // Read response body
    var result []byte
    _, err = resp.Body.Read(result)
    return result, err
}

// Example usage
func main() {
    api := NewKeplorAPI("{{.Info.BaseURL}}")
    
    // Register user
    registerData := map[string]interface{}{
        "email":    "user@example.com",
        "username": "username123",
        "password": "securepassword123",
        "theme":    "dark",
    }
    
    result, err := api.request("POST", "/api/v1/auth/register", registerData)
    if err != nil {
        fmt.Printf("Registration failed: %v\\n", err)
        return
    }
    fmt.Printf("Registration result: %s\\n", string(result))
}
` + "`" + `

### Python (using requests)

` + "`" + `python
import requests
import json

class KeplorAPI:
    def __init__(self, base_url="{{.Info.BaseURL}}"):
        self.base_url = base_url
        self.token = None
    
    def set_token(self, token):
        self.token = token
    
    def request(self, method, endpoint, data=None):
        url = f"{self.base_url}{endpoint}"
        headers = {"Content-Type": "application/json"}
        
        if self.token:
            headers["Authorization"] = f"Bearer {self.token}"
        
        response = requests.request(
            method=method,
            url=url,
            headers=headers,
            json=data,
            timeout=30
        )
        
        response.raise_for_status()
        return response.json()
    
    def register(self, email, username, password, theme="auto"):
        data = {
            "email": email,
            "username": username,
            "password": password,
            "theme": theme
        }
        return self.request("POST", "/api/v1/auth/register", data)
    
    def login(self, identifier, password):
        data = {
            "identifier": identifier,
            "password": password
        }
        result = self.request("POST", "/api/v1/auth/login", data)
        if result.get("data", {}).get("token"):
            self.set_token(result["data"]["token"])
        return result

# Example usage
api = KeplorAPI()

# Register user
try:
    result = api.register(
        email="user@example.com",
        username="username123",
        password="securepassword123",
        theme="dark"
    )
    print("Registration successful:", result)
except Exception as e:
    print("Registration failed:", e)

# Login
try:
    result = api.login("user@example.com", "securepassword123")
    print("Login successful:", result)
except Exception as e:
    print("Login failed:", e)
` + "`" + `

### Node.js (using axios)

` + "`" + `javascript
const axios = require('axios');

class KeplorAPI {
    constructor(baseURL = '{{.Info.BaseURL}}') {
        this.baseURL = baseURL;
        this.token = null;
        this.client = axios.create({
            baseURL: this.baseURL,
            timeout: 30000,
            headers: {
                'Content-Type': 'application/json'
            }
        });
    }

    setToken(token) {
        this.token = token;
        this.client.defaults.headers.common['Authorization'] = 'Bearer ' + token;
    }

    async request(method, endpoint, data = null) {
        try {
            const response = await this.client.request({
                method,
                url: endpoint,
                data
            });
            return response.data;
        } catch (error) {
            if (error.response) {
                throw new Error('HTTP ' + error.response.status + ': ' + error.response.data.message);
            }
            throw error;
        }
    }

    async register(email, username, password, theme = 'auto') {
        return await this.request('POST', '/api/v1/auth/register', {
            email,
            username,
            password,
            theme
        });
    }

    async login(identifier, password) {
        const result = await this.request('POST', '/api/v1/auth/login', {
            identifier,
            password
        });
        
        if (result.data && result.data.token) {
            this.setToken(result.data.token);
        }
        return result;
    }
}

// Example usage
const api = new KeplorAPI();

async function main() {
    try {
        // Register user
        const registerResult = await api.register(
            'user@example.com',
            'username123',
            'securepassword123',
            'dark'
        );
        console.log('Registration successful:', registerResult);

        // Login
        const loginResult = await api.login('user@example.com', 'securepassword123');
        console.log('Login successful:', loginResult);
    } catch (error) {
        console.error('Operation failed:', error.message);
    }
}

main();
` + "`" + `

## Best Practices

### 1. Error Handling
Always implement proper error handling for API responses. Check both HTTP status codes and the response body for error details.

### 2. Token Management
- Store JWT tokens securely
- Implement token refresh logic if needed
- Clear tokens on logout or expiration

### 3. Rate Limiting
- Implement exponential backoff for retries
- Respect the Retry-After header
- Monitor your request rates

### 4. Validation
- Validate data before sending to the API
- Handle validation errors gracefully
- Provide user-friendly error messages

### 5. Security
- Never log sensitive data (passwords, tokens)
- Use HTTPS in production
- Implement proper input sanitization

## Testing

### Environment Variables
Set up environment variables for different environments:

` + "`" + `bash
# Development
export KEPLOR_API_URL="http://localhost:8080"
export KEPLOR_API_TOKEN="your-dev-token"

# Production
export KEPLOR_API_URL="https://api.keplor.com"
export KEPLOR_API_TOKEN="your-prod-token"
` + "`" + `

### Health Checks
Always implement health checks in your integration:

` + "`" + `
GET {{.Info.BaseURL}}/api/v1/health
` + "`" + `

## Support

For API support and questions:
- Check the API documentation
- Review error responses for troubleshooting
- Monitor API status endpoints
- Contact the development team for issues

## Changelog

### Version {{.Info.Version}}
- Initial API release
- Authentication endpoints
- User management
- Health monitoring
- Email operations
- Token management
`
