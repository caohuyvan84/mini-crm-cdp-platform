# API Gateway Service

The API Gateway serves as the single entry point for all client requests to the Mini CRM/CDP platform. It handles authentication, routing, rate limiting, and provides cross-cutting concerns like logging and monitoring.

## Features

- **Request Routing**: Routes requests to appropriate microservices
- **Authentication & Authorization**: JWT token validation with Keycloak integration
- **Rate Limiting**: Redis-based rate limiting and throttling
- **Circuit Breaker**: Fault tolerance for downstream services
- **Structured Logging**: JSON logging with correlation IDs
- **Health Checks**: Kubernetes-ready health endpoints
- **Metrics**: Prometheus metrics collection
- **CORS Support**: Cross-origin resource sharing configuration

## Architecture

The API Gateway is built with:
- **Golang 1.21**: High-performance HTTP handling
- **Gin Framework**: Fast HTTP router and middleware
- **Redis**: Caching and rate limiting
- **Keycloak**: Authentication and authorization
- **Prometheus**: Metrics collection

## Configuration

Configuration is handled through environment variables:

### Server Configuration
- `ENVIRONMENT`: Application environment (development/production)
- `PORT`: Server port (default: 8080)
- `LOG_LEVEL`: Logging level (debug/info/warn/error)
- `READ_TIMEOUT`: HTTP read timeout (default: 15s)
- `WRITE_TIMEOUT`: HTTP write timeout (default: 15s)
- `IDLE_TIMEOUT`: HTTP idle timeout (default: 60s)

### Keycloak Configuration
- `KEYCLOAK_URL`: Keycloak server URL
- `KEYCLOAK_REALM`: Keycloak realm name
- `KEYCLOAK_CLIENT_ID`: Client ID for API access
- `KEYCLOAK_CLIENT_SECRET`: Client secret for API access

### Redis Configuration
- `REDIS_ADDR`: Redis server address (default: localhost:6379)
- `REDIS_PASSWORD`: Redis password (optional)
- `REDIS_DB`: Redis database number (default: 0)

### Service Endpoints
- `OBJECT_MANAGEMENT_SERVICE`: Object Management Service URL
- `USER_MANAGEMENT_SERVICE`: User Management Service URL
- `UI_CONFIGURATION_SERVICE`: UI Configuration Service URL

### Rate Limiting
- `RATE_LIMIT_RPM`: Requests per minute limit (default: 1000)
- `RATE_LIMIT_BURST`: Burst size for rate limiting (default: 100)

## API Endpoints

### Health Checks
- `GET /health` - Overall health status
- `GET /health/ready` - Readiness probe
- `GET /health/live` - Liveness probe

### Metrics
- `GET /metrics` - Prometheus metrics

### API Routes (v1)
All API routes are prefixed with `/api/v1`:

#### Object Management
- `GET /objects` - List object schemas
- `POST /objects` - Create object schema
- `GET /objects/{name}` - Get object schema
- `PUT /objects/{name}` - Update object schema
- `DELETE /objects/{name}` - Delete object schema
- `GET /objects/{name}/instances` - List object instances
- `POST /objects/{name}/instances` - Create object instance
- `GET /objects/{name}/instances/{id}` - Get object instance
- `PUT /objects/{name}/instances/{id}` - Update object instance
- `DELETE /objects/{name}/instances/{id}` - Delete object instance

#### User Management
- `POST /auth/login` - User authentication
- `POST /auth/logout` - User logout
- `POST /auth/refresh` - Token refresh
- `GET /users` - List users
- `POST /users` - Create user
- `GET /users/{id}` - Get user
- `PUT /users/{id}` - Update user

#### UI Configuration
- `GET /ui/layouts/{objectType}` - Get layout configuration
- `POST /ui/layouts` - Create layout
- `PUT /ui/layouts/{id}` - Update layout
- `GET /ui/preferences/{userId}` - Get user preferences
- `PUT /ui/preferences/{userId}` - Update user preferences

## Development

### Prerequisites
- Go 1.21+
- Redis server
- Keycloak server (for authentication)

### Running Locally
```bash
# Install dependencies
go mod download

# Run the service
go run main.go
```

### Building
```bash
# Build binary
go build -o api-gateway

# Build Docker image
docker build -t api-gateway .
```

### Testing
```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## Docker Deployment

```bash
# Build image
docker build -t mini-crm-cdp/api-gateway .

# Run container
docker run -p 8080:8080 \
  -e REDIS_ADDR=redis:6379 \
  -e KEYCLOAK_URL=http://keycloak:8081 \
  mini-crm-cdp/api-gateway
```

## Kubernetes Deployment

The service includes Kubernetes-ready health checks:
- Readiness probe: `/health/ready`
- Liveness probe: `/health/live`

Example deployment configuration is available in the `k8s/` directory.

## Monitoring

The service exposes Prometheus metrics at `/metrics` including:
- HTTP request duration and count
- Active connections
- Error rates
- Custom business metrics

## Security

- All requests are logged with correlation IDs
- Sensitive information is not logged
- CORS is properly configured
- Rate limiting prevents abuse
- Circuit breakers provide fault tolerance