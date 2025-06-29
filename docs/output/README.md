# Keplor Core API

Comprehensive API for Keplor Core backend services

**Version:** 1.0.0  
**Base URL:** http://localhost:8080  
**Generated:** 2025-06-29 18:02:02 UTC

## Quick Start

### Authentication
All authenticated endpoints require a Bearer token in the Authorization header:
`
Authorization: Bearer <your-jwt-token>
`

### Base URL
`
http://localhost:8080
`

## Endpoints


### POST /api/v1/auth/verify-email

VerifyEmail verifies a user's email address using a verification token.
It validates the token, marks the email as verified, and sends a confirmation email.


**🌐 Public Endpoint**



**Request Body:**
`json
{
  "content_type": "application/json"
}
`


**Responses:**


---

### GET /api/v1/health

HealthHandler responds to HTTP health check requests with comprehensive health information.

Provides detailed status of all application components and dependencies.
Returns comprehensive health status with system metrics.


**🌐 Public Endpoint**




**Responses:**


---

### GET /api/v1/health/readiness

ReadinessHandler checks if the service is ready to accept traffic.

Verifies that all critical dependencies are available and functioning.
Returns readiness status for container orchestration systems.


**🌐 Public Endpoint**




**Responses:**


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


**🔒 Authentication Required**




**Responses:**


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


**🔒 Authentication Required**




**Responses:**


---

### POST /api/v1/auth/register

Register creates a new user account with the provided information.
It validates the registration request, hashes the password, creates the user record,
and sends a verification email. The user account is created but email verification
is required before login is allowed.


**🌐 Public Endpoint**



**Request Body:**
`json
{
  "content_type": "application/json"
}
`


**Responses:**


---

### POST /api/v1/auth/reset-password

ResetPassword resets a user's password using a reset token.
It validates the token, updates the password hash, and sends a confirmation email.


**🌐 Public Endpoint**



**Request Body:**
`json
{
  "content_type": "application/json"
}
`


**Responses:**


---

### PUT /api/v1/auth/update

UpdateUser updates a user's information (email and/or username).
It validates the changes and ensures data integrity while updating the record.


**🔒 Authentication Required**




**Responses:**


---

### DELETE /api/v1/auth/delete

DeleteAccount permanently removes a user account and all associated data.
This operation is irreversible and should be used with caution.


**🔒 Authentication Required**




**Responses:**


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


**🔒 Authentication Required**




**Responses:**


---

### GET /api/v1/health/simple

SimpleHealthHandler provides a simple health check for load balancers and monitoring systems.

Returns a basic "OK" or "UNHEALTHY" response without detailed information.
Returns plain text response for load balancer compatibility.


**🌐 Public Endpoint**




**Responses:**


---

### POST /api/v1/auth/forgot-password

ForgotPassword initiates the password reset process for a user.
It sends a password reset email if the user exists, but does not reveal
whether the email exists or not for security reasons.


**🌐 Public Endpoint**




**Responses:**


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




