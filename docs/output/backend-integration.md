# Keplor Core API - Backend Integration Guide

Comprehensive API for Keplor Core backend services

**Version:** 1.0.0  
**Base URL:** http://localhost:8080  
**Generated:** 2025-06-29 18:02:02 UTC

## Overview

This guide provides comprehensive information for integrating with the Keplor Core API API from backend applications. The API follows RESTful principles and uses JSON for data exchange.

## Authentication

### JWT Token Authentication

Most endpoints require authentication using JWT tokens. Include the token in the Authorization header:

`
Authorization: Bearer <your-jwt-token>
`

### Public Endpoints

The following endpoints do not require authentication:



- **POST** /api/v1/auth/verify-email - VerifyEmail verifies a user's email address using a verification token.



- **GET** /api/v1/health - HealthHandler responds to HTTP health check requests with comprehensive health information.



- **GET** /api/v1/health/readiness - ReadinessHandler checks if the service is ready to accept traffic.







- **POST** /api/v1/auth/register - Register creates a new user account with the provided information.



- **POST** /api/v1/auth/reset-password - ResetPassword resets a user's password using a reset token.









- **GET** /api/v1/health/simple - SimpleHealthHandler provides a simple health check for load balancers and monitoring systems.



- **POST** /api/v1/auth/forgot-password - ForgotPassword initiates the password reset process for a user.



## API Endpoints


### POST /api/v1/auth/verify-email

VerifyEmail verifies a user's email address using a verification token.
It validates the token, marks the email as verified, and sends a confirmation email.


**Authentication:** Not required



#### Request

**Content-Type:** application/json


**Schema:** #/components/schemas/VerifyEmailRequest


**Example:**
`json
{
  // Request body example would go here
}
`


#### Responses



---

### GET /api/v1/health

HealthHandler responds to HTTP health check requests with comprehensive health information.

Provides detailed status of all application components and dependencies.
Returns comprehensive health status with system metrics.


**Authentication:** Not required




#### Responses



---

### GET /api/v1/health/readiness

ReadinessHandler checks if the service is ready to accept traffic.

Verifies that all critical dependencies are available and functioning.
Returns readiness status for container orchestration systems.


**Authentication:** Not required




#### Responses



---

### POST /api/v1/tokens/generate

GenerateToken creates a new token for the specified user and type.

Parameters:
  - ctx: Context for timeout and cancellation control
  - userID: User identifier for token association
  - tokenType: Type of token to generate
  - expiresIn: Duration until token expiration

Returns:
  - string: Generated plain text token
  - error: HTTPError if token generation fails


**Authentication:** Required




#### Responses



---

### POST /api/v1/tokens/validate

ValidateToken validates a token and returns its details if valid.

Parameters:
  - ctx: Context for timeout and cancellation control
  - plainToken: Plain text token to validate
  - tokenType: Expected token type

Returns:
  - *Token: Token metadata if valid
  - error: HTTPError if token is invalid or expired


**Authentication:** Required




#### Responses



---

### POST /api/v1/auth/register

Register creates a new user account with the provided information.
It validates the registration request, hashes the password, creates the user record,
and sends a verification email. The user account is created but email verification
is required before login is allowed.


**Authentication:** Not required



#### Request

**Content-Type:** application/json


**Schema:** #/components/schemas/RegisterRequest


**Example:**
`json
{
  // Request body example would go here
}
`


#### Responses



---

### POST /api/v1/auth/reset-password

ResetPassword resets a user's password using a reset token.
It validates the token, updates the password hash, and sends a confirmation email.


**Authentication:** Not required



#### Request

**Content-Type:** application/json


**Schema:** #/components/schemas/ResetPasswordRequest


**Example:**
`json
{
  // Request body example would go here
}
`


#### Responses



---

### PUT /api/v1/auth/update

UpdateUser updates a user's information (email and/or username).
It validates the changes and ensures data integrity while updating the record.


**Authentication:** Required




#### Responses



---

### DELETE /api/v1/auth/delete

DeleteAccount permanently removes a user account and all associated data.
This operation is irreversible and should be used with caution.


**Authentication:** Required




#### Responses



---

### POST /api/v1/email/send

SendEmail sends an email via SMTP with appropriate security settings.
It handles SMTP connection, authentication, and email delivery with
environment-specific security configurations.

Parameters:
  - to: Recipient email address
  - subject: Email subject line
  - body: Email body content

Returns:
  - error: HTTPError if email sending fails, nil otherwise

Example:

	err := sender.SendEmail("user@example.com", "Welcome", "Welcome to our platform!")


**Authentication:** Required




#### Responses



---

### GET /api/v1/health/simple

SimpleHealthHandler provides a simple health check for load balancers and monitoring systems.

Returns a basic "OK" or "UNHEALTHY" response without detailed information.
Returns plain text response for load balancer compatibility.


**Authentication:** Not required




#### Responses



---

### POST /api/v1/auth/forgot-password

ForgotPassword initiates the password reset process for a user.
It sends a password reset email if the user exists, but does not reveal
whether the email exists or not for security reasons.


**Authentication:** Not required




#### Responses



---


## Data Models


### APIDocumentation



**Type:** object


**Properties:**

- `components` (object) - 

- `endpoints` (array) - 

- `generated_at` () - 

- `info` (object) - 

- `paths` () - 




### APIError



**Type:** object


**Properties:**

- `code` (string) - 

- `field` (string) - 

- `message` (string) - 




### APIResponse



**Type:** object


**Properties:**

- `data` (object) - 

- `errors` (array) - 

- `message` (string) - 

- `meta` (object) - 

- `success` (boolean) - 




### AuthenticationErrorResponse



**Type:** object


**Properties:**

- `code` (string) - 

- `message` (string) - 




### Component



**Type:** object


**Properties:**

- `Description` (string) - 

- `Examples` () - 

- `Name` (string) - 

- `Schema` (object) - 

- `Type` (string) - 




### Components



**Type:** object


**Properties:**

- `headers` () - 

- `parameters` () - 

- `requestBodies` () - 

- `responses` () - 

- `schemas` () - 




### Config



**Type:** object


**Properties:**

- `BaseURL` (string) - 

- `Description` (string) - 

- `IncludeExamples` (boolean) - 

- `IncludeTests` (boolean) - 

- `OutputPath` (string) - 

- `SourcePath` (string) - 

- `Title` (string) - 

- `Version` (string) - 




### DatabaseHealthCheck



**Type:** object


**Properties:**

- `db` () - 




### DefaultLogger



**Type:** object


**Properties:**

- `logger` () - 




### DeleteAccountRequest



**Type:** object


**Properties:**

- `confirmation` (string) - 

- `identifier` (string) - 

- `password` (string) - 




### DeleteAccountResponse



**Type:** object


**Properties:**

- `message` (string) - 




### DeleteAllTokensRequest



**Type:** object


**Properties:**

- `user_id` (string) - 




### DeleteAllTokensResponse



**Type:** object


**Properties:**

- `message` (string) - 




### DeleteTokenRequest



**Type:** object


**Properties:**

- `token` (string) - 




### DeleteTokenResponse



**Type:** object


**Properties:**

- `message` (string) - 




### DocumentationGenerator



**Type:** object


**Properties:**

- `apiDocs` (object) - 

- `components` () - 

- `config` (object) - 

- `endpoints` () - 




### EmailErrorResponse



**Type:** object


**Properties:**

- `code` (string) - 

- `message` (string) - 




### EmailService



**Type:** object


**Properties:**

- `sender` (object) - 

- `tokenSvc` () - 




### EmailTemplate



**Type:** object


**Properties:**

- `Body` (string) - 

- `ExpiresIn` () - 

- `Subject` (string) - 

- `TokenType` (string) - 




### EndpointInfo



**Type:** object


**Properties:**

- `auth` (boolean) - 

- `description` (string) - 

- `examples` () - 

- `method` (string) - 

- `path` (string) - 

- `request` (object) - 

- `responses` () - 

- `summary` (string) - 

- `tags` (array) - 




### ErrorResponse



**Type:** object


**Properties:**

- `message` (string) - 




### ForgotPasswordRequest



**Type:** object


**Properties:**

- `email` (string) - 




### ForgotPasswordResponse



**Type:** object


**Properties:**

- `message` (string) - 




### GenerateTokenRequest



**Type:** object


**Properties:**

- `expires_in` (integer) - 

- `token_type` (string) - 




### GenerateTokenResponse



**Type:** object


**Properties:**

- `expires_at` () - 

- `token` (string) - 

- `token_type` (string) - 




### HTTPError



**Type:** object


**Properties:**

- `Err` (object) - 

- `Message` (string) - 

- `Status` (integer) - 




### HTTPHandler



**Type:** object


**Properties:**

- `log` () - 

- `svc` (object) - 




### Header



**Type:** object


**Properties:**

- `description` (string) - 

- `example` (string) - 

- `format` (string) - 

- `type` (string) - 




### HealthCheckResult



**Type:** object


**Properties:**

- `duration` (string) - 

- `error` (string) - 

- `last_checked` () - 

- `message` (string) - 

- `name` (string) - 

- `status` (object) - 




### HealthResponse



**Type:** object


**Properties:**

- `checks` () - 

- `status` (object) - 

- `summary` (object) - 

- `timestamp` () - 

- `uptime` (string) - 

- `version` (string) - 




### HealthSummary



**Type:** object


**Properties:**

- `degraded` (integer) - 

- `healthy` (integer) - 

- `total` (integer) - 

- `unhealthy` (integer) - 




### Info



**Type:** object


**Properties:**

- `base_url` (string) - 

- `description` (string) - 

- `title` (string) - 

- `version` (string) - 




### LoginRequest



**Type:** object


**Properties:**

- `identifier` (string) - 

- `password` (string) - 




### LoginResponse



**Type:** object


**Properties:**

- `token` (string) - 

- `user` (object) - 




### MediaType



**Type:** object


**Properties:**

- `examples` () - 

- `schema` (object) - 




### MetaInfo



**Type:** object


**Properties:**

- `request_id` (string) - 

- `timestamp` () - 

- `version` (string) - 




### Method



**Type:** object


**Properties:**

- `description` (string) - 

- `examples` () - 

- `parameters` (array) - 

- `requestBody` (object) - 

- `responses` () - 

- `summary` (string) - 

- `tags` (array) - 




### Parameter



**Type:** object


**Properties:**

- `description` (string) - 

- `example` () - 

- `format` (string) - 

- `in` (string) - 

- `name` (string) - 

- `required` (boolean) - 

- `type` (string) - 

- `validation` (object) - 




### Path



**Type:** object


**Properties:**

- `description` (string) - 

- `examples` () - 

- `methods` () - 

- `parameters` (array) - 

- `responses` () - 

- `summary` (string) - 

- `tags` (array) - 




### RegisterRequest



**Type:** object


**Properties:**

- `email` (string) - 

- `password` (string) - 

- `theme` (string) - 

- `username` (string) - 




### RegisterResponse



**Type:** object


**Properties:**

- `email` (string) - 

- `message` (string) - 

- `username` (string) - 




### RequestBody



**Type:** object


**Properties:**

- `content` () - 

- `description` (string) - 

- `examples` () - 

- `required` (boolean) - 




### RequestContext



**Type:** object


**Properties:**

- `IP` (string) - 

- `RequestID` (string) - 

- `UserAgent` (string) - 

- `UserID` (string) - 




### RequestInfo



**Type:** object


**Properties:**

- `content_type` (string) - 

- `example` () - 

- `schema` (object) - 

- `validation` () - 




### RequestMiddleware



**Type:** object




### ResetPasswordRequest



**Type:** object


**Properties:**

- `new_password` (string) - 

- `token` (string) - 




### ResetPasswordResponse



**Type:** object


**Properties:**

- `message` (string) - 




### Response



**Type:** object


**Properties:**

- `content` () - 

- `description` (string) - 

- `examples` () - 

- `headers` () - 




### ResponseInfo



**Type:** object


**Properties:**

- `content_type` (string) - 

- `description` (string) - 

- `example` () - 

- `schema` (object) - 




### SMTPSender



**Type:** object


**Properties:**

- `Env` (string) - 

- `From` (string) - 

- `Host` (string) - 

- `Password` (string) - 

- `Port` (string) - 

- `Username` (string) - 




### Schema



**Type:** object


**Properties:**

- `$ref` (string) - 

- `description` (string) - 

- `enum` (array) - 

- `example` () - 

- `format` (string) - 

- `items` (object) - 

- `maxLength` (integer) - 

- `minLength` (integer) - 

- `pattern` (string) - 

- `properties` () - 

- `required` (array) - 

- `type` (string) - 




### SendEmailRequest



**Type:** object


**Properties:**

- `body` (string) - 

- `subject` (string) - 

- `to` (string) - 




### SendEmailResponse



**Type:** object


**Properties:**

- `email_id` (string) - 

- `message` (string) - 

- `sent_at` () - 




### Service



**Type:** object


**Properties:**

- `repo` (object) - 




### SystemHealthMetrics



**Type:** object


**Properties:**

- `cpu_usage` (number) - 

- `disk_usage` (integer) - 

- `last_updated` () - 

- `memory_usage` (integer) - 

- `num_goroutine` (integer) - 




### Token



**Type:** object


**Properties:**

- `CreatedAt` () - 

- `ExpiresAt` () - 

- `ID` (string) - 

- `Type` (string) - 

- `UpdatedAt` () - 

- `UserID` (string) - 




### TokenErrorResponse



**Type:** object


**Properties:**

- `code` (string) - 

- `message` (string) - 




### TokenValidationErrorResponse



**Type:** object


**Properties:**

- `code` (string) - 

- `field` (string) - 

- `message` (string) - 




### UpdateUserRequest



**Type:** object


**Properties:**

- `email` (string) - 

- `theme` (string) - 

- `username` (string) - 




### UpdateUserResponse



**Type:** object


**Properties:**

- `message` (string) - 

- `user` (object) - 




### User



**Type:** object


**Properties:**

- `CreatedAt` () - 

- `Email` (string) - 

- `EmailVerified` (boolean) - 

- `ID` () - 

- `Password` (string) - 

- `Theme` (string) - 

- `UpdatedAt` () - 

- `Username` (string) - 




### UserResponse



**Type:** object


**Properties:**

- `email` (string) - 

- `id` () - 

- `theme` (string) - 

- `username` (string) - 




### ValidateTokenRequest



**Type:** object


**Properties:**

- `token` (string) - 

- `token_type` (string) - 




### ValidateTokenResponse



**Type:** object


**Properties:**

- `expires_at` () - 

- `token_type` (string) - 

- `user_id` (string) - 

- `valid` (boolean) - 




### Validation



**Type:** object


**Properties:**

- `enum` (array) - 

- `format` (string) - 

- `maxLength` (integer) - 

- `minLength` (integer) - 

- `pattern` (string) - 

- `required` (boolean) - 




### ValidationError



**Type:** object


**Properties:**

- `Field` (string) - 

- `Message` (string) - 




### ValidationErrorResponse



**Type:** object


**Properties:**

- `code` (string) - 

- `field` (string) - 

- `message` (string) - 




### VerifyEmailRequest



**Type:** object


**Properties:**

- `email` (string) - 

- `password` (string) - 

- `token` (string) - 




### VerifyEmailResponse



**Type:** object


**Properties:**

- `email` (string) - 

- `email_verified` (boolean) - 

- `message` (string) - 




### tokenRepository



**Type:** object


**Properties:**

- `db` () - 




### userRepository



**Type:** object


**Properties:**

- `db` () - 





## Error Handling

The API uses standard HTTP status codes and returns error responses in the following format:

`json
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
`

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

`go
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
    api := NewKeplorAPI("http://localhost:8080")
    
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
`

### Python (using requests)

`python
import requests
import json

class KeplorAPI:
    def __init__(self, base_url="http://localhost:8080"):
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
`

### Node.js (using axios)

`javascript
const axios = require('axios');

class KeplorAPI {
    constructor(baseURL = 'http://localhost:8080') {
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
`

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

`bash
# Development
export KEPLOR_API_URL="http://localhost:8080"
export KEPLOR_API_TOKEN="your-dev-token"

# Production
export KEPLOR_API_URL="https://api.keplor.com"
export KEPLOR_API_TOKEN="your-prod-token"
`

### Health Checks
Always implement health checks in your integration:

`
GET http://localhost:8080/api/v1/health
`

## Support

For API support and questions:
- Check the API documentation
- Review error responses for troubleshooting
- Monitor API status endpoints
- Contact the development team for issues

## Changelog

### Version 1.0.0
- Initial API release
- Authentication endpoints
- User management
- Health monitoring
- Email operations
- Token management
