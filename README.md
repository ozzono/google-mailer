# Google Mailer

An experimental Gmail email sender using OAuth2 authentication and Gin web framework with SQLite database for token persistence.

⚠️ **Warning**: This is an unfinished experiment and should not be used in production.

## Features

- OAuth2 authentication with Google Gmail API
- RESTful API endpoints for sending emails
- SQLite database with GORM for token storage
- Gin web framework for HTTP routing

## Prerequisites

- Go 1.19+
- Google Cloud Console project with Gmail API enabled
- OAuth2 credentials (Client ID and Client Secret)

## Setup

1. Set environment variables:
   ```bash
   export GOOGLE_CLIENT_ID="your_client_id"
   export GOOGLE_CLIENT_SECRET="your_client_secret"
   export CALLBACK_REDIRECT="http://localhost:8080/callback"
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the application:
   ```bash
   go run main.go
   ```

## API Endpoints

- `GET /auth` - Initiate OAuth2 authentication
- `GET /callback` - OAuth2 callback handler
- `POST /send-email` - Send email (requires authentication)

### Send Email Payload
```json
{
  "to": "recipient@example.com",
  "from": "sender@gmail.com",
  "subject": "Email Subject",
  "body": "Email body content"
}
```

## Usage

1. Visit `http://localhost:8080/auth` to authenticate with Google
2. Complete OAuth2 flow through the callback
3. Use `/send-email` endpoint to send emails

## Database

The application uses SQLite (`tokens.db`) to store OAuth2 tokens with GORM for ORM operations.
