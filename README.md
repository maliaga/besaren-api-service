# Besaren API Service

A simple REST API service built with Go that returns sample data.

## Features

- RESTful API endpoints
- JSON responses
- Sample data for users, products, and general information

## Endpoints

- `GET /` - Home endpoint with API information
- `GET /api/users` - Returns sample user data
- `GET /api/products` - Returns sample product data
- `GET /api/sample` - Returns general sample data

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone or navigate to the project directory
2. Initialize dependencies (if needed):
   ```bash
   go mod tidy
   ```

### Running the Server

```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Testing the API

You can test the endpoints using curl or any HTTP client:

```bash
# Home endpoint
curl http://localhost:8080/

# Users endpoint
curl http://localhost:8080/api/users

# Products endpoint
curl http://localhost:8080/api/products

# Sample endpoint
curl http://localhost:8080/api/sample
```

Or open the URLs in your browser.

## Response Format

All endpoints return JSON responses in the following format:

```json
{
  "success": true,
  "message": "Description message",
  "data": { ... }
}
```

## Build

To build the application:

```bash
go build -o besaren-api-service
```

Then run the binary:

```bash
./besaren-api-service
```
