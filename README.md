# TODO-API

A simple TODO management API example written in Go. The project uses Echo for HTTP, MongoDB for storage, and JWT for authentication.

## Features

- User registration and login with password encryption
- JWT authentication (Access + Refresh tokens)
- CRUD operations on tasks (List, Create, Read, Update, Delete)
- Unit tests using MongoDB

## Project Structure (Key Files)

- `cmd/api/main.go` — Server entry point
- `config/config.go` — Configuration structure and YAML loading
- `internal/user` — User-related logic and handlers
- `internal/todo` — Task-related logic and handlers
- `internal/pkg/mongo` — MongoDB connection (client)
- `tests/` — Tests

## Prerequisites

- Go >= 1.25
- MongoDB (address configured in `config/config.local.yaml`)
- (For integration tests or container-based tests) Docker

## Sample Configuration

The default config file is `config/config.local.yaml` and follows the structure defined in `config.Config` in `config/config.go`. Example:

```yaml
server:
	port: 8080
	mode: dev
mongo:
	uri: "mongodb://localhost:27017"
	dbname: "todo"
auth:
	access_secret: "your-access-secret"
	refresh_secret: "your-refresh-secret"
	access_ttl_min: 15
	refresh_ttl_hour: 24
log:
	level: "info"
```

Note: Replace `access_secret` and `refresh_secret` with strong, secure values.

## Setup and Running

Dependencies are managed with Go modules. To run the server:

```powershell
# Run from project root
go run ./cmd/api
```

The server loads config from `./config/config.local.yaml`. Make sure MongoDB is running at the configured address.

Logs are written to `logs/app.log` (as configured in `cmd/api/main.go`).

## API

All responses are in JSON format. Key endpoints:

Public:

- POST /register — User registration

  - Body: `{ "email": "user@example.com", "password": "secret" }`
  - Response 201: `{ "access_token": "...", "refresh_token": "..." }`

- POST /login — Login

  - Body: `{ "email": "user@example.com", "password": "secret" }`
  - Response 200: `{ "access_token": "...", "refresh_token": "..." }`

- POST /auth/refresh — Get new access token
  - Body: `{ "refresh_token": "..." }`
  - Response 200: `{ "access_token": "..." }`

Protected (all routes below require `Authorization: Bearer <access_token>` header):

- GET /todos — List tasks

  - Response 200: `[{ "id": "...", "title": "...", "done": false, "created_at": "..." }, ...]`

- POST /todos — Create task

  - Body: `{ "title": "My task" }`
  - Response 201: `{"id": "...", "title": "My task", "done": false, "created_at": "..."}`

- GET /todos/:id — Get a task

- PUT /todos/:id — Update

  - Sample body: `{ "title": "Updated", "done": true }` (fields are optional)

- DELETE /todos/:id — Delete
  - Response 204: No content

Sample request using curl (PowerShell):

```powershell
# Register
curl -Method POST -Uri http://localhost:8080/register -Body (ConvertTo-Json @{email='u@example.com'; password='secret'}) -ContentType 'application/json'

# List todos example (after getting access token)
curl -Headers @{Authorization = "Bearer <ACCESS_TOKEN>"} http://localhost:8080/todos
```

## Tests

Tests are in the `tests/` directory. Unit/integration tests may require MongoDB or Docker (for Testcontainers).

To run all tests:

```powershell
go test ./... -v
```

If using Testcontainers or Docker, ensure Docker is running before running tests.

## Development Notes

- Config file is at `config/config.local.yaml` and must be set up before running.
- MongoDB client is configured in `internal/pkg/mongo` and required indexes are created in `cmd/api/main.go` (e.g., unique index on user emails).

## Improvement Suggestions

- Add OpenAPI/Swagger documentation
- Add CI (GitHub Actions) for tests and linting
- Add a Dockerfile for containerized deployment

## Contact

If you have questions or find issues, please open an issue.
