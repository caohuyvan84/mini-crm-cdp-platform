# Mini CRM/CDP Platform

A comprehensive microservices-based Customer Relationship Management and Customer Data Platform built with modern technologies.

## Architecture Overview

This platform consists of multiple microservices designed for scalability, maintainability, and high performance:

### Core Services

- **API Gateway** (Go) - Entry point with load balancing, rate limiting, and authentication
- **User Management Service** (.NET) - Authentication, authorization, and user audit logging
- **UI Configuration Service** (.NET) - Dynamic UI layouts and user preferences
- **Object Management Service** (Go) - Dynamic schema management and object relationships

### Infrastructure

- **Database Layer**: PostgreSQL (primary), Redis (caching), Elasticsearch (search), InfluxDB (metrics)
- **Identity Management**: Keycloak with custom themes and multiple identity providers
- **Containerization**: Docker with docker-compose for easy deployment
- **Testing**: Property-based testing framework for correctness validation

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+
- .NET 8.0+
- Python 3.9+ (for testing)

### Running the Platform

1. **Start the database infrastructure:**
   ```bash
   cd database
   docker-compose up -d
   ./init_database.sh
   ```

2. **Start Keycloak:**
   ```bash
   cd keycloak
   ./setup-keycloak.sh
   ```

3. **Start the API Gateway:**
   ```bash
   cd api-gateway
   go run main.go
   ```

4. **Start the microservices:**
   ```bash
   # User Management Service
   cd user-management-service
   dotnet run

   # UI Configuration Service
   cd ui-configuration-service
   dotnet run

   # Object Management Service
   cd object-management-service
   go run main.go
   ```

## Service Details

### API Gateway (Port: 8080)
- Load balancing across service instances
- Rate limiting and circuit breaker patterns
- JWT authentication middleware
- Request/response logging and metrics

### User Management Service (Port: 5001)
- User CRUD operations
- Role-based access control (RBAC)
- Keycloak integration
- Comprehensive audit logging

### UI Configuration Service (Port: 5002)
- Dynamic UI layout management
- User preference storage
- Redis caching for performance
- Multi-tenant support

### Object Management Service (Port: 8081)
- Dynamic schema creation and validation
- Object instance management
- Relationship mapping
- Elasticsearch integration for advanced search

## Database Schema

The platform uses a multi-database approach:

- **PostgreSQL**: Primary data storage for users, objects, and configurations
- **Redis**: Session storage and caching layer
- **Elasticsearch**: Full-text search and analytics
- **InfluxDB**: Time-series data for metrics and audit logs

## Testing

The platform includes comprehensive testing:

```bash
# Run property-based tests
cd tests
./run_property_tests.sh

# Run unit tests for Go services
go test ./...

# Run unit tests for .NET services
dotnet test
```

## Configuration

### Environment Variables

Key configuration files:
- `api-gateway/internal/config/config.go`
- `user-management-service/appsettings.json`
- `ui-configuration-service/appsettings.json`
- `object-management-service/.env.example`

### Keycloak Setup

The platform includes pre-configured Keycloak realms with:
- Custom CRM theme
- Multiple identity providers (Google, Microsoft, LDAP, SAML)
- Role and permission mappings

## Development

### Project Structure

```
├── api-gateway/              # Go-based API Gateway
├── user-management-service/  # .NET User Management
├── ui-configuration-service/ # .NET UI Configuration
├── object-management-service/# Go Object Management
├── database/                 # Database configurations and migrations
├── keycloak/                # Identity management setup
├── tests/                   # Property-based testing framework
└── .kiro/specs/             # Feature specifications and tasks
```

### Adding New Features

1. Create a feature specification in `.kiro/specs/`
2. Follow the requirements → design → tasks workflow
3. Implement with property-based testing
4. Update documentation

## Deployment

### Docker Deployment

Each service includes a Dockerfile and can be deployed using:

```bash
docker-compose up -d
```

### Production Considerations

- Configure proper secrets management
- Set up monitoring and logging
- Configure backup strategies for databases
- Implement proper CI/CD pipelines

## Contributing

1. Fork the repository
2. Create a feature branch
3. Follow the spec-driven development process
4. Add comprehensive tests
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For questions and support, please refer to the individual service README files or create an issue in the repository.