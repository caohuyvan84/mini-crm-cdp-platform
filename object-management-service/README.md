# Object Management Service

The Object Management Service is a core microservice of the Mini CRM/CDP No-Code Platform, responsible for managing dynamic object definitions and instances with high-performance concurrent processing.

## Features

- **Dynamic Object Schema Management**: Create, update, and version object schemas without code changes
- **Object Instance CRUD Operations**: Full lifecycle management of object instances with validation
- **Relationship Management**: Define and enforce relationships between objects with referential integrity
- **Advanced Search and Filtering**: Complex queries with Elasticsearch integration
- **High Performance**: Built with Golang for superior concurrency and minimal latency
- **Caching**: Redis integration for optimal performance
- **Clean Architecture**: Separation of concerns with domain-driven design

## Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL with pgx driver
- **Cache**: Redis
- **Validation**: go-playground/validator
- **Logging**: Logrus with structured logging
- **Configuration**: Environment variables with godotenv

## Project Structure

```
object-management-service/
├── internal/
│   ├── app/                    # Application setup and configuration
│   ├── config/                 # Configuration management
│   ├── domain/                 # Domain models and interfaces
│   ├── infrastructure/         # External dependencies (database, cache)
│   ├── repository/             # Data access layer (to be implemented)
│   ├── service/                # Business logic layer (to be implemented)
│   └── handlers/               # HTTP handlers (to be implemented)
├── main.go                     # Application entry point
├── go.mod                      # Go module definition
├── .env.example               # Environment variables example
└── README.md                  # This file
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- Redis 6+

### Installation

1. Clone the repository and navigate to the service directory:
```bash
cd object-management-service
```

2. Install dependencies:
```bash
go mod tidy
```

3. Copy the environment configuration:
```bash
cp .env.example .env
```

4. Update the `.env` file with your database and Redis connection details.

5. Run the service:
```bash
go run main.go
```

The service will start on port 8080 by default.

### Health Check

Check if the service is running:
```bash
curl http://localhost:8080/health
```

## API Endpoints

### Object Schema Management
- `GET /v1/objects` - List all object schemas
- `POST /v1/objects` - Create new object schema
- `GET /v1/objects/{name}` - Get object schema details
- `PUT /v1/objects/{name}` - Update object schema
- `DELETE /v1/objects/{name}` - Delete object schema

### Object Instance Management
- `GET /v1/objects/{name}/instances` - List object instances
- `POST /v1/objects/{name}/instances` - Create object instance
- `GET /v1/objects/{name}/instances/{id}` - Get object instance
- `PUT /v1/objects/{name}/instances/{id}` - Update object instance
- `DELETE /v1/objects/{name}/instances/{id}` - Delete object instance

## Configuration

The service is configured using environment variables. See `.env.example` for all available options.

### Key Configuration Options

- `SERVER_PORT`: HTTP server port (default: 8080)
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: PostgreSQL connection
- `REDIS_ADDRESS`: Redis server address (default: localhost:6379)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/object-management-service main.go
```

### Docker Build

```bash
docker build -t object-management-service .
```

## Architecture

The service follows Clean Architecture principles:

- **Domain Layer**: Contains business entities and interfaces
- **Infrastructure Layer**: Implements external dependencies (database, cache)
- **Service Layer**: Contains business logic and use cases
- **Handler Layer**: HTTP request/response handling

## Performance Features

- **Connection Pooling**: Optimized PostgreSQL connection management
- **Redis Caching**: Frequently accessed data caching
- **Concurrent Processing**: Goroutine-based request handling
- **Structured Logging**: Correlation IDs for distributed tracing

## Security

- Input validation using go-playground/validator
- SQL injection prevention with parameterized queries
- CORS configuration for cross-origin requests
- Structured error handling without sensitive data exposure

## Monitoring

- Health check endpoint for service monitoring
- Structured logging with correlation IDs
- Connection pool statistics
- Request/response logging with performance metrics