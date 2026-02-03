# User Management Service

A comprehensive .NET Core 8 service for managing users, roles, and permissions in the Mini CRM/CDP platform.

## Features

- **User Management**: Complete CRUD operations for users with Keycloak synchronization
- **Role-Based Access Control (RBAC)**: Hierarchical role and permission system
- **Keycloak Integration**: SSO and external identity provider support
- **Audit Logging**: Comprehensive audit trail for all operations
- **RESTful API**: Well-documented API with Swagger/OpenAPI support
- **Security**: JWT authentication, authorization, and security headers
- **Health Checks**: Built-in health monitoring endpoints

## Architecture

The service follows Clean Architecture principles:

- **Controllers**: API endpoints and HTTP handling
- **Application Layer**: Business logic and services
- **Domain Layer**: Entities and business rules
- **Infrastructure Layer**: Data access and external integrations

## Key Components

### Services
- `UserService`: User management operations
- `RoleService`: Role management and assignment
- `PermissionService`: Permission management
- `AuthenticationService`: JWT token handling
- `AuthorizationService`: Permission checking
- `AuditService`: Audit logging
- `KeycloakService`: Keycloak integration

### Entities
- `User`: User accounts with Keycloak sync
- `Role`: System roles with permissions
- `Permission`: Granular access permissions
- `AuditLog`: Audit trail entries

## API Endpoints

### Users
- `GET /api/users` - List users with pagination
- `POST /api/users` - Create new user
- `GET /api/users/{id}` - Get user details
- `PUT /api/users/{id}` - Update user
- `DELETE /api/users/{id}` - Delete user
- `POST /api/users/{id}/activate` - Activate user
- `POST /api/users/{id}/deactivate` - Deactivate user

### Roles
- `GET /api/roles` - List roles
- `POST /api/roles` - Create role
- `GET /api/roles/{id}` - Get role details
- `PUT /api/roles/{id}` - Update role
- `DELETE /api/roles/{id}` - Delete role

### Permissions
- `GET /api/permissions` - List permissions
- `POST /api/permissions` - Create permission
- `GET /api/permissions/{id}` - Get permission details

### Authentication
- `POST /api/auth/login` - User login
- `POST /api/auth/refresh` - Refresh token
- `POST /api/auth/logout` - User logout

### Audit
- `GET /api/audit` - Get audit logs
- `GET /api/audit/users/{id}` - Get user audit logs
- `GET /api/audit/export` - Export audit logs

## Configuration

### Database
Configure PostgreSQL connection in `appsettings.json`:

```json
{
  "ConnectionStrings": {
    "DefaultConnection": "Host=localhost;Database=user_management;Username=postgres;Password=password"
  }
}
```

### Keycloak
Configure Keycloak integration:

```json
{
  "Keycloak": {
    "Authority": "http://localhost:8080/realms/crm-realm",
    "ClientId": "user-management-service",
    "ClientSecret": "your-client-secret"
  }
}
```

### JWT Settings
Configure JWT authentication:

```json
{
  "JwtSettings": {
    "SecretKey": "your-secret-key",
    "Issuer": "user-management-service",
    "Audience": "crm-platform",
    "ExpirationMinutes": 60
  }
}
```

## Running the Service

1. **Prerequisites**:
   - .NET 8 SDK
   - PostgreSQL database
   - Keycloak server (optional)

2. **Database Setup**:
   ```bash
   dotnet ef database update
   ```

3. **Run the Service**:
   ```bash
   dotnet run
   ```

4. **Access Swagger UI**:
   Navigate to `http://localhost:5000` for API documentation

## Security Features

- JWT Bearer token authentication
- Role-based authorization
- Security headers (HSTS, CSP, etc.)
- Input validation with FluentValidation
- Audit logging for all operations
- Password hashing and secure storage

## Health Checks

The service provides health check endpoints:
- `/health` - Overall health status
- `/health/ready` - Readiness probe
- `/health/live` - Liveness probe

## Logging

Uses Serilog for structured logging:
- Console output for development
- File logging with daily rotation
- Structured JSON format for production

## Testing

Run unit tests:
```bash
dotnet test
```

## Deployment

The service is containerized and can be deployed using Docker:

```bash
docker build -t user-management-service .
docker run -p 5000:8080 user-management-service
```

## Integration

This service integrates with:
- **Keycloak**: For SSO and identity management
- **PostgreSQL**: For data persistence
- **Redis**: For caching and session management
- **InfluxDB**: For audit log time-series data
- **API Gateway**: For routing and load balancing

## Development Status

✅ **Completed Features**:
- Complete .NET Core service structure
- Keycloak integration service
- User management operations
- Role and permission management
- Audit logging service
- RESTful API with Swagger documentation
- JWT authentication and authorization
- Health checks and monitoring
- Input validation and error handling
- Security headers and best practices

The service is ready for integration testing and deployment.