# Design Document: Mini CRM/CDP No-Code Platform

## Overview

The Mini CRM/CDP No-Code Platform is designed as a microservices-based system that enables organizations in the Banking, Financial Services, and Insurance (BFSI) sector to create and manage customer relationships through dynamic, configurable objects without requiring programming expertise.

This design focuses on Phase 1 (MVP) implementation, establishing the core foundation with Object Management Service as the primary component, supported by essential services for user management, API gateway, and basic UI configuration.

The system architecture prioritizes:
- **Flexibility**: Dynamic object creation and schema management
- **Scalability**: Microservices architecture with independent scaling
- **Security**: Role-based access control and comprehensive audit logging
- **Integration**: RESTful APIs for external system connectivity
- **User Experience**: Intuitive interfaces for both administrators and end users

## Architecture

### System Architecture Overview

The platform follows a microservices architecture pattern with the following key components:

```mermaid
graph TB
    subgraph "Client Layer"
        WEB[Web Application]
        MOBILE[Mobile App]
        API_CLIENT[External API Clients]
    end
    
    subgraph "API Layer"
        GATEWAY[API Gateway + Load Balancer<br/>Golang + Gin]
        CDN[CDN for Static Assets]
    end
    
    subgraph "Identity & Access Management"
        KEYCLOAK[Keycloak<br/>SSO & Identity Provider]
        LDAP[LDAP/Active Directory]
        SAML[SAML Providers]
        OAUTH[OAuth Providers<br/>Google, Microsoft]
    end
    
    subgraph "Core Services"
        OMS[Object Management Service<br/>Golang + Gin]
        UMS[User Management Service<br/>.NET Core + ASP.NET]
        UCS[UI Configuration Service<br/>.NET Core + ASP.NET]
    end
    
    subgraph "Data Layer"
        subgraph "Primary Database"
            PG_PRIMARY[(PostgreSQL Primary)]
            PG_REPLICA1[(PostgreSQL Read Replica 1)]
            PG_REPLICA2[(PostgreSQL Read Replica 2)]
        end
        
        subgraph "Caching & Search"
            REDIS_CLUSTER[(Redis Cluster)]
            ELASTICSEARCH[(Elasticsearch Cluster)]
        end
        
        subgraph "Analytics & Audit"
            INFLUXDB[(InfluxDB)]
            KAFKA[Apache Kafka]
        end
    end
    
    subgraph "Monitoring & Observability"
        PROMETHEUS[Prometheus]
        GRAFANA[Grafana]
        LOGS[Centralized Logging]
        TRACING[OpenTelemetry Tracing]
    end
    
    WEB --> CDN
    MOBILE --> CDN
    API_CLIENT --> GATEWAY
    CDN --> GATEWAY
    
    GATEWAY --> KEYCLOAK
    WEB --> KEYCLOAK
    MOBILE --> KEYCLOAK
    
    KEYCLOAK --> LDAP
    KEYCLOAK --> SAML
    KEYCLOAK --> OAUTH
    
    GATEWAY --> OMS
    GATEWAY --> UMS
    GATEWAY --> UCS
    
    UMS --> KEYCLOAK
    
    OMS --> PG_PRIMARY
    OMS --> PG_REPLICA1
    OMS --> PG_REPLICA2
    OMS --> REDIS_CLUSTER
    OMS --> ELASTICSEARCH
    
    UMS --> PG_PRIMARY
    UMS --> REDIS_CLUSTER
    
    UCS --> PG_PRIMARY
    UCS --> REDIS_CLUSTER
    
    OMS --> KAFKA
    UMS --> KAFKA
    UCS --> KAFKA
    
    KAFKA --> INFLUXDB
    KAFKA --> ELASTICSEARCH
    
    PG_PRIMARY --> PG_REPLICA1
    PG_PRIMARY --> PG_REPLICA2
    
    OMS --> PROMETHEUS
    UMS --> PROMETHEUS
    UCS --> PROMETHEUS
    GATEWAY --> PROMETHEUS
    KEYCLOAK --> PROMETHEUS
    PROMETHEUS --> GRAFANA
    
    OMS --> TRACING
    UMS --> TRACING
    UCS --> TRACING
    GATEWAY --> TRACING
    KEYCLOAK --> TRACING
```

### Database Architecture Strategy

#### Primary Database: PostgreSQL with JSONB

**Rationale**: PostgreSQL provides the perfect balance of ACID compliance, JSON flexibility, and performance for the Mini CRM/CDP platform:

- **JSONB Support**: Native support for dynamic object schemas without sacrificing query performance
- **Advanced Indexing**: GIN indexes on JSONB fields for fast queries on dynamic attributes
- **ACID Compliance**: Essential for financial services data integrity requirements
- **Horizontal Scaling**: Built-in partitioning and read replica support
- **Rich Query Capabilities**: Complex joins, window functions, and JSON path queries

#### Caching Strategy: Redis Cluster

**Purpose**: Multi-layer caching for optimal performance:
- **Session Storage**: User sessions and authentication tokens
- **Query Result Caching**: Frequently accessed object instances and schemas
- **Real-time Data**: User preferences and UI configurations
- **Rate Limiting**: API throttling counters and abuse prevention

#### Search and Analytics: Elasticsearch

**Purpose**: Advanced search capabilities beyond SQL:
- **Full-text Search**: Search across all object instance data
- **Complex Filtering**: Multi-field filters with aggregations
- **Real-time Indexing**: Automatic synchronization with PostgreSQL changes
- **Analytics**: Customer behavior analysis and reporting

#### Audit and Compliance: InfluxDB

**Purpose**: Optimized for time-series audit data:
- **High Write Throughput**: Handle millions of audit events per day
- **Automatic Retention**: Configurable data retention policies
- **Compression**: Efficient storage for long-term compliance requirements
- **Time-based Queries**: Fast queries for audit trail analysis

### Data Partitioning and Scaling Strategy

#### PostgreSQL Partitioning
```sql
-- Partition object instances by object type for better performance
CREATE TABLE object_instances (
    id UUID NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    data JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL
) PARTITION BY HASH (object_type);

-- Create partitions for different object types
CREATE TABLE object_instances_contacts PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 0);
CREATE TABLE object_instances_tickets PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 1);
CREATE TABLE object_instances_contracts PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 2);
CREATE TABLE object_instances_leads PARTITION OF object_instances
    FOR VALUES WITH (MODULUS 4, REMAINDER 3);
```

#### Read Replica Configuration
- **Primary**: Write operations and real-time reads
- **Read Replicas**: Reporting queries and bulk data exports
- **Connection Pooling**: PgBouncer for connection management
- **Load Balancing**: Automatic read/write splitting

#### Performance Optimization Indexes
```sql
-- Optimized indexes for dynamic object queries
CREATE INDEX CONCURRENTLY idx_object_instances_type_created 
    ON object_instances (object_type, created_at DESC);

-- JSONB GIN indexes for dynamic field queries
CREATE INDEX CONCURRENTLY idx_object_instances_data_gin 
    ON object_instances USING GIN (data);

-- Specific JSONB path indexes for common queries
CREATE INDEX CONCURRENTLY idx_object_instances_email 
    ON object_instances USING GIN ((data->>'email'));

-- Composite indexes for relationship queries
CREATE INDEX CONCURRENTLY idx_relationships_from_to_type 
    ON object_relationships (from_instance_id, to_instance_id, relationship_type);
```

### Technology Stack

#### Backend Services Architecture

**Primary Services**: Golang and .NET Core microservices
- **Golang Services**: High-performance services requiring concurrent processing (Object Management Service, API Gateway)
- **.NET Core Services**: Enterprise-grade services with complex business logic (User Management Service, UI Configuration Service)

**Technology Selection Rationale**:

**Golang Advantages**:
- **Superior Concurrency**: Native goroutines handle thousands of concurrent requests efficiently
- **Memory Safety**: Garbage collection with minimal overhead, preventing memory leaks
- **Fast Compilation**: Quick build times enable rapid development cycles
- **Minimal Attack Surface**: Smaller runtime reduces security vulnerabilities
- **High Performance**: Compiled binaries with excellent throughput for API-heavy workloads
- **Strong Standard Library**: Built-in HTTP server, JSON handling, and cryptographic functions

**.NET Core Advantages**:
- **Enterprise Security**: Comprehensive security framework with built-in protection against common vulnerabilities
- **Mature Ecosystem**: Extensive libraries for authentication, authorization, and enterprise integration
- **Type Safety**: Strong typing system prevents runtime errors and improves code reliability
- **Advanced ORM**: Entity Framework Core provides robust database abstraction with migration support
- **Excellent Tooling**: Rich debugging, profiling, and monitoring capabilities
- **Cross-Platform**: Runs efficiently on Linux containers in production environments

**Security Benefits Over Node.js**:
- **Reduced Third-Party Dependencies**: Both Golang and .NET Core have comprehensive standard libraries, reducing reliance on potentially vulnerable third-party packages
- **Memory Safety**: Compiled languages with garbage collection prevent buffer overflows and memory corruption attacks
- **Static Analysis**: Compile-time checks catch security issues before deployment
- **Enterprise-Grade Security**: .NET Core includes built-in protection against OWASP Top 10 vulnerabilities

**Performance Benefits**:
- **Lower Resource Usage**: Compiled binaries consume less memory and CPU compared to interpreted Node.js
- **Better Concurrency**: Golang's goroutines and .NET Core's async/await patterns handle concurrent requests more efficiently
- **Faster Startup Times**: Compiled applications start faster than Node.js applications with large dependency trees
- **Predictable Performance**: No V8 garbage collection pauses affecting response times

#### Infrastructure Stack

- **Databases**: 
  - **Primary OLTP**: PostgreSQL 14+ with JSONB for dynamic schema support
  - **Caching Layer**: Redis Cluster for session management and query caching
  - **Search Engine**: Elasticsearch for full-text search and complex filtering
  - **Time-Series Data**: InfluxDB for audit logs and performance metrics
  - **Read Replicas**: PostgreSQL read replicas for query load distribution
- **Identity & Access Management**: Keycloak for SSO, OAuth 2.0, and external identity provider integration
- **API Gateway**: Kong or AWS API Gateway with rate limiting
- **Authentication**: JWT tokens with OAuth 2.0 and refresh token rotation via Keycloak
- **Message Queue**: Apache Kafka for event streaming and audit log processing
- **Monitoring**: Structured logging with correlation IDs, Prometheus metrics
- **Container Orchestration**: Kubernetes for service deployment and scaling
- **Service Mesh**: Istio for secure service-to-service communication

## Components and Interfaces

### 1. API Gateway (Golang)

**Purpose**: Single entry point for all client requests, handling authentication, routing, and cross-cutting concerns.

**Technology Choice**: Golang with Gin framework for high-performance HTTP handling and minimal latency.

**Key Responsibilities**:
- Request authentication and authorization
- Rate limiting and throttling
- Request/response transformation
- Load balancing to microservices
- API versioning support
- Circuit breaker implementation

**Interfaces**:
```go
type APIGatewayConfig struct {
    Routes                  []RouteConfig      `json:"routes"`
    AuthenticationProviders []AuthProvider     `json:"authProviders"`
    RateLimits             []RateLimitConfig  `json:"rateLimits"`
}

type RouteConfig struct {
    Path         string     `json:"path"`
    Method       string     `json:"method"`
    TargetService string    `json:"targetService"`
    AuthRequired bool       `json:"authRequired"`
    Permissions  []string   `json:"permissions"`
}

type RateLimitConfig struct {
    Path        string `json:"path"`
    RequestsPerMinute int `json:"requestsPerMinute"`
    BurstSize   int    `json:"burstSize"`
}
```

**Performance Optimizations**:
- Connection pooling for downstream services
- Response caching with Redis integration
- Graceful degradation during service failures
- Prometheus metrics collection for monitoring

### 2. Object Management Service (Golang)

**Purpose**: Core service managing dynamic object definitions and instances with high-performance concurrent processing.

**Technology Choice**: Golang for superior concurrency handling and efficient JSON processing with JSONB database operations.

**Key Responsibilities**:
- Object schema definition and validation
- Object instance CRUD operations with concurrent safety
- Relationship management with referential integrity
- Data integrity enforcement
- Schema evolution support
- Real-time validation and caching

**Interfaces**:
```go
type ObjectSchema struct {
    ID            string                 `json:"id" db:"id"`
    Name          string                 `json:"name" db:"name"`
    Version       int                    `json:"version" db:"version"`
    Fields        []FieldDefinition      `json:"fields" db:"fields"`
    Relationships []RelationshipDefinition `json:"relationships" db:"relationships"`
    CreatedAt     time.Time              `json:"createdAt" db:"created_at"`
    UpdatedAt     time.Time              `json:"updatedAt" db:"updated_at"`
}

type FieldDefinition struct {
    Name            string           `json:"name"`
    Type            FieldType        `json:"type"`
    Required        bool             `json:"required"`
    Unique          bool             `json:"unique"`
    DefaultValue    interface{}      `json:"defaultValue,omitempty"`
    ValidationRules []ValidationRule `json:"validationRules"`
}

type ObjectInstance struct {
    ID            string                 `json:"id" db:"id"`
    ObjectType    string                 `json:"objectType" db:"object_type"`
    Data          map[string]interface{} `json:"data" db:"data"`
    Relationships []RelationshipInstance `json:"relationships"`
    CreatedAt     time.Time              `json:"createdAt" db:"created_at"`
    UpdatedAt     time.Time              `json:"updatedAt" db:"updated_at"`
    CreatedBy     string                 `json:"createdBy" db:"created_by"`
    UpdatedBy     string                 `json:"updatedBy" db:"updated_by"`
}

// Concurrent-safe validation interface
type ValidationService interface {
    ValidateSchema(ctx context.Context, schema *ObjectSchema) error
    ValidateInstance(ctx context.Context, schema *ObjectSchema, instance *ObjectInstance) error
    ValidateBatch(ctx context.Context, schema *ObjectSchema, instances []*ObjectInstance) []error
}
```

**API Endpoints**:
- `GET /v1/objects` - List all object schemas
- `POST /v1/objects` - Create new object schema
- `GET /v1/objects/{objectName}` - Get object schema details
- `PUT /v1/objects/{objectName}` - Update object schema
- `GET /v1/objects/{objectName}/instances` - List object instances with pagination
- `POST /v1/objects/{objectName}/instances` - Create object instance
- `GET /v1/objects/{objectName}/instances/{id}` - Get object instance
- `PUT /v1/objects/{objectName}/instances/{id}` - Update object instance
- `DELETE /v1/objects/{objectName}/instances/{id}` - Delete object instance
- `POST /v1/objects/{objectName}/instances/batch` - Bulk operations

**Performance Features**:
- Goroutine-based concurrent request handling
- Connection pooling with pgxpool for PostgreSQL
- Redis caching for frequently accessed schemas
- Elasticsearch integration for complex queries
- Structured logging with correlation IDs

### 3. User Management Service (.NET Core)

**Purpose**: Handles user authentication, authorization, and role-based access control with enterprise-grade security, integrated with Keycloak for SSO and external identity providers.

**Technology Choice**: .NET Core 8 with ASP.NET Core Identity integrated with Keycloak for comprehensive identity management and external system integration.

**Key Responsibilities**:
- User authentication and session management via Keycloak integration
- Role and permission management with fine-grained control
- RBAC enforcement across all services
- User profile management and synchronization
- Audit logging for security events
- SSO integration with external identity providers (LDAP, SAML, OAuth)
- API key management for external integrations

**Keycloak Integration Architecture**:
```csharp
public class KeycloakAuthenticationService : IAuthenticationService
{
    private readonly HttpClient _keycloakClient;
    private readonly KeycloakOptions _options;
    private readonly ILogger<KeycloakAuthenticationService> _logger;

    public async Task<AuthenticationResult> AuthenticateAsync(LoginRequest request)
    {
        var tokenRequest = new
        {
            grant_type = "password",
            client_id = _options.ClientId,
            client_secret = _options.ClientSecret,
            username = request.Username,
            password = request.Password,
            scope = "openid profile email"
        };

        var response = await _keycloakClient.PostAsJsonAsync("/auth/realms/crm/protocol/openid-connect/token", tokenRequest);
        
        if (response.IsSuccessStatusCode)
        {
            var tokenResponse = await response.Content.ReadFromJsonAsync<KeycloakTokenResponse>();
            return new AuthenticationResult
            {
                IsSuccess = true,
                AccessToken = tokenResponse.AccessToken,
                RefreshToken = tokenResponse.RefreshToken,
                ExpiresIn = tokenResponse.ExpiresIn
            };
        }

        return new AuthenticationResult { IsSuccess = false };
    }
}
```

**Interfaces**:
```csharp
public class User
{
    public Guid Id { get; set; }
    public string Username { get; set; }
    public string Email { get; set; }
    public List<Role> Roles { get; set; }
    public bool IsActive { get; set; }
    public DateTime? LastLoginAt { get; set; }
    public DateTime CreatedAt { get; set; }
    public string KeycloakId { get; set; } // Link to Keycloak user
    public Dictionary<string, string> ExternalProviderIds { get; set; } // LDAP, SAML IDs
}

public class Role
{
    public Guid Id { get; set; }
    public string Name { get; set; }
    public List<Permission> Permissions { get; set; }
    public string Description { get; set; }
    public string KeycloakRoleId { get; set; } // Link to Keycloak role
}

public class Permission
{
    public string Resource { get; set; } // object type or system resource
    public List<Action> Actions { get; set; } // create, read, update, delete
    public List<PermissionCondition> Conditions { get; set; }
}

// SSO and external integration interfaces
public interface IExternalIdentityService
{
    Task<User> SynchronizeUserFromExternalProviderAsync(string providerId, string externalUserId);
    Task<List<Role>> GetExternalRolesAsync(string providerId, string externalUserId);
    Task<bool> ValidateExternalTokenAsync(string providerId, string token);
}

// Authentication service interface with Keycloak integration
public interface IAuthenticationService
{
    Task<AuthenticationResult> AuthenticateAsync(LoginRequest request);
    Task<AuthenticationResult> AuthenticateWithSSOAsync(string provider, string token);
    Task<TokenRefreshResult> RefreshTokenAsync(string refreshToken);
    Task<bool> ValidateTokenAsync(string token);
    Task RevokeTokenAsync(string token);
    Task<SSOUrlResult> GetSSOLoginUrlAsync(string provider, string returnUrl);
}

// Authorization service interface
public interface IAuthorizationService
{
    Task<bool> AuthorizeAsync(ClaimsPrincipal user, string resource, string action);
    Task<List<Permission>> GetUserPermissionsAsync(Guid userId);
    Task<bool> HasPermissionAsync(Guid userId, string resource, string action);
    Task SynchronizeRolesWithKeycloakAsync();
}
```

**API Endpoints**:
- `POST /v1/auth/login` - User authentication (local or via Keycloak)
- `POST /v1/auth/sso/{provider}` - SSO authentication initiation
- `POST /v1/auth/sso/callback` - SSO callback handling
- `POST /v1/auth/refresh` - Token refresh
- `POST /v1/auth/logout` - User logout (including Keycloak logout)
- `GET /v1/users` - List users (admin only)
- `POST /v1/users` - Create user
- `GET /v1/users/{id}` - Get user details
- `PUT /v1/users/{id}` - Update user
- `POST /v1/users/{id}/sync` - Synchronize user with external provider
- `GET /v1/roles` - List roles
- `POST /v1/roles` - Create role
- `PUT /v1/roles/{id}` - Update role permissions
- `POST /v1/roles/sync` - Synchronize roles with Keycloak

**SSO and External Integration Features**:
- **Keycloak Integration**: Complete OAuth 2.0/OpenID Connect integration
- **Multiple Identity Providers**: Support for LDAP, Active Directory, SAML, Google, Microsoft
- **User Synchronization**: Automatic user and role synchronization from external systems
- **Session Management**: Centralized session management via Keycloak
- **API Key Management**: Generate and manage API keys for external system integration
- **Audit Integration**: All authentication events logged to audit system

**Security Features**:
- ASP.NET Core Identity integration with Keycloak
- JWT tokens with refresh token rotation via Keycloak
- Password policies enforced through Keycloak
- Account lockout protection
- Two-factor authentication support via Keycloak
- Comprehensive audit logging
- OWASP security headers implementation
- Cross-origin resource sharing (CORS) configuration

### 4. UI Configuration Service (.NET Core)

**Purpose**: Manages user interface layouts and configurations for dynamic objects with complex business logic.

**Technology Choice**: .NET Core 8 for robust data modeling, Entity Framework Core for complex relationships, and comprehensive validation frameworks.

**Key Responsibilities**:
- Layout definition and storage with versioning
- User preference management
- Dynamic UI rendering configuration
- Multi-layout support per object type
- Theme and branding customization
- Responsive design configuration

**Interfaces**:
```csharp
public class UILayout
{
    public Guid Id { get; set; }
    public string ObjectType { get; set; }
    public string Name { get; set; }
    public bool IsDefault { get; set; }
    public List<LayoutSection> Sections { get; set; }
    public List<string> ApplicableRoles { get; set; }
    public int Version { get; set; }
    public DateTime CreatedAt { get; set; }
    public DateTime UpdatedAt { get; set; }
}

public class LayoutSection
{
    public Guid Id { get; set; }
    public string Title { get; set; }
    public List<FieldLayout> Fields { get; set; }
    public int DisplayOrder { get; set; }
    public bool Collapsible { get; set; }
    public string CssClass { get; set; }
}

public class FieldLayout
{
    public string FieldName { get; set; }
    public string DisplayName { get; set; }
    public int Width { get; set; }
    public bool Required { get; set; }
    public bool ReadOnly { get; set; }
    public int DisplayOrder { get; set; }
    public string ValidationMessage { get; set; }
    public Dictionary<string, object> CustomProperties { get; set; }
}

// Configuration service interface
public interface IUIConfigurationService
{
    Task<UILayout> GetLayoutAsync(string objectType, string roleName = null);
    Task<UILayout> CreateLayoutAsync(UILayout layout);
    Task<UILayout> UpdateLayoutAsync(Guid layoutId, UILayout layout);
    Task<bool> DeleteLayoutAsync(Guid layoutId);
    Task<List<UILayout>> GetLayoutsForObjectTypeAsync(string objectType);
}
```

**API Endpoints**:
- `GET /v1/ui/layouts/{objectType}` - Get layout for object type
- `POST /v1/ui/layouts` - Create new layout
- `PUT /v1/ui/layouts/{id}` - Update layout
- `DELETE /v1/ui/layouts/{id}` - Delete layout
- `GET /v1/ui/preferences/{userId}` - Get user preferences
- `PUT /v1/ui/preferences/{userId}` - Update user preferences
- `GET /v1/ui/themes` - List available themes

**Enterprise Features**:
- Entity Framework Core for complex data relationships
- Comprehensive validation with FluentValidation
- Caching with IMemoryCache and Redis integration
- Configuration versioning and rollback capabilities
- Multi-tenant layout support
- Real-time configuration updates via SignalR

## Data Models

### Core Data Entities

#### Object Schema Storage
```sql
-- Objects table stores object definitions
CREATE TABLE objects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    display_name VARCHAR(200) NOT NULL,
    description TEXT,
    schema_definition JSONB NOT NULL,
    version INTEGER DEFAULT 1,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id)
);

-- Object instances stored with flexible JSON structure
CREATE TABLE object_instances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(100) REFERENCES objects(name),
    data JSONB NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),
    updated_by UUID REFERENCES users(id)
);

-- Relationships between object instances
CREATE TABLE object_relationships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_instance_id UUID REFERENCES object_instances(id),
    to_instance_id UUID REFERENCES object_instances(id),
    relationship_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id)
);
```

#### User Management Schema
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_roles (
    user_id UUID REFERENCES users(id),
    role_id UUID REFERENCES roles(id),
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id UUID REFERENCES roles(id),
    permission_id UUID REFERENCES permissions(id),
    PRIMARY KEY (role_id, permission_id)
);
```

#### Audit Trail Schema (InfluxDB)
```sql
-- InfluxDB measurement for audit logs
CREATE MEASUREMENT audit_events (
  time TIMESTAMP,
  user_id STRING,
  action STRING,
  resource_type STRING,
  resource_id STRING,
  ip_address STRING,
  user_agent STRING,
  old_values JSON,
  new_values JSON,
  session_id STRING,
  request_id STRING
);

-- Retention policy for compliance
CREATE RETENTION POLICY "audit_retention" ON "crm_audit" 
  DURATION 7y REPLICATION 1 DEFAULT;
```

### Service Communication

Services communicate through:
- **Synchronous**: RESTful HTTP APIs with gRPC for high-performance inter-service communication
- **Asynchronous**: Apache Kafka for event streaming and audit logging
- **Database per Service**: Each microservice maintains its own database with shared read replicas
- **Event Sourcing**: Critical operations use event sourcing for audit compliance
- **Service Discovery**: Kubernetes service discovery with health checks
- **Circuit Breaker**: Hystrix pattern implementation for fault tolerance

### Inter-Service Communication Patterns

#### Golang to .NET Core Communication
```go
// Golang service calling .NET Core service
type UserServiceClient struct {
    httpClient *http.Client
    baseURL    string
}

func (c *UserServiceClient) ValidateUser(ctx context.Context, userID string) (*UserValidationResponse, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", 
        fmt.Sprintf("%s/v1/users/%s/validate", c.baseURL, userID), nil)
    if err != nil {
        return nil, err
    }
    
    // Add correlation ID for tracing
    req.Header.Set("X-Correlation-ID", getCorrelationID(ctx))
    req.Header.Set("Authorization", getBearerToken(ctx))
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result UserValidationResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    return &result, nil
}
```

#### .NET Core to Golang Communication
```csharp
// .NET Core service calling Golang service
public class ObjectServiceClient
{
    private readonly HttpClient _httpClient;
    private readonly ILogger<ObjectServiceClient> _logger;

    public async Task<ObjectSchema> GetObjectSchemaAsync(string objectType, CancellationToken cancellationToken = default)
    {
        var request = new HttpRequestMessage(HttpMethod.Get, $"/v1/objects/{objectType}");
        
        // Add correlation ID for distributed tracing
        request.Headers.Add("X-Correlation-ID", Activity.Current?.Id ?? Guid.NewGuid().ToString());
        
        var response = await _httpClient.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();
        
        var content = await response.Content.ReadAsStringAsync(cancellationToken);
        return JsonSerializer.Deserialize<ObjectSchema>(content, new JsonSerializerOptions
        {
            PropertyNamingPolicy = JsonNamingPolicy.CamelCase
        });
    }
}
```

### Scalability and Performance Considerations

#### Horizontal Scaling Strategy
- **Microservices**: Independent scaling based on load patterns
- **Database Sharding**: Partition data by tenant or object type
- **CDN Integration**: Static assets and API responses caching
- **Auto-scaling**: Kubernetes-based container orchestration with HPA (Horizontal Pod Autoscaler)

#### Container Strategy
**Golang Services**:
- Multi-stage Docker builds for minimal image size
- Distroless base images for security
- Static binary compilation for fast startup times
- Resource limits: 100m CPU, 128Mi memory (minimum)

**.NET Core Services**:
- ASP.NET Core runtime images
- Multi-stage builds with SDK and runtime separation
- ReadyToRun images for faster startup
- Resource limits: 200m CPU, 256Mi memory (minimum)

**Example Dockerfile for Golang Service**:
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM gcr.io/distroless/static-debian11
COPY --from=builder /app/main /
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/main"]
```

**Example Dockerfile for .NET Core Service**:
```dockerfile
# Build stage
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /src
COPY ["UserManagementService.csproj", "."]
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /app/publish --no-restore

# Runtime stage
FROM mcr.microsoft.com/dotnet/aspnet:8.0
WORKDIR /app
COPY --from=build /app/publish .
EXPOSE 80
EXPOSE 443
ENTRYPOINT ["dotnet", "UserManagementService.dll"]
```

#### Keycloak Deployment and Configuration

**Keycloak Container Strategy**:
```dockerfile
FROM quay.io/keycloak/keycloak:23.0
COPY realm-config.json /opt/keycloak/data/import/
COPY themes/crm-theme /opt/keycloak/themes/crm-theme
ENV KEYCLOAK_ADMIN=admin
ENV KEYCLOAK_ADMIN_PASSWORD=admin123
ENV KC_DB=postgres
ENV KC_DB_URL=jdbc:postgresql://postgres:5432/keycloak
ENV KC_DB_USERNAME=keycloak
ENV KC_DB_PASSWORD=keycloak123
ENTRYPOINT ["/opt/keycloak/bin/kc.sh", "start", "--import-realm"]
```

**Keycloak Realm Configuration**:
```json
{
  "realm": "crm",
  "enabled": true,
  "sslRequired": "external",
  "registrationAllowed": false,
  "loginWithEmailAllowed": true,
  "duplicateEmailsAllowed": false,
  "resetPasswordAllowed": true,
  "editUsernameAllowed": false,
  "bruteForceProtected": true,
  "permanentLockout": false,
  "maxFailureWaitSeconds": 900,
  "minimumQuickLoginWaitSeconds": 60,
  "waitIncrementSeconds": 60,
  "quickLoginCheckMilliSeconds": 1000,
  "maxDeltaTimeSeconds": 43200,
  "failureFactor": 30,
  "clients": [
    {
      "clientId": "crm-api",
      "enabled": true,
      "clientAuthenticatorType": "client-secret",
      "secret": "crm-api-secret",
      "standardFlowEnabled": true,
      "serviceAccountsEnabled": true,
      "authorizationServicesEnabled": true
    }
  ],
  "identityProviders": [
    {
      "alias": "ldap",
      "providerId": "ldap",
      "enabled": true,
      "config": {
        "vendor": "ad",
        "connectionUrl": "ldap://ldap.company.com:389",
        "usersDn": "ou=users,dc=company,dc=com",
        "bindDn": "cn=admin,dc=company,dc=com",
        "bindCredential": "admin-password"
      }
    }
  ]
}
```

**Kubernetes Deployment for Keycloak**:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: keycloak
spec:
  replicas: 2
  selector:
    matchLabels:
      app: keycloak
  template:
    metadata:
      labels:
        app: keycloak
    spec:
      containers:
      - name: keycloak
        image: quay.io/keycloak/keycloak:23.0
        env:
        - name: KEYCLOAK_ADMIN
          value: admin
        - name: KEYCLOAK_ADMIN_PASSWORD
          valueFrom:
            secretKeyRef:
              name: keycloak-secret
              key: admin-password
        - name: KC_DB
          value: postgres
        - name: KC_DB_URL
          value: jdbc:postgresql://postgres:5432/keycloak
        - name: KC_HOSTNAME
          value: auth.crm.company.com
        ports:
        - containerPort: 8080
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        readinessProbe:
          httpGet:
            path: /realms/master
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
```

#### Performance Targets
- **API Response Time**: < 100ms for cached queries, < 200ms for database queries
- **Concurrent Users**: Support 10,000+ concurrent users with proper caching
- **Data Volume**: Handle 100M+ object instances with partitioning
- **Search Performance**: < 50ms for Elasticsearch queries with proper indexing

#### Monitoring and Observability
- **Database Metrics**: Query performance, connection pooling, replication lag
- **Cache Hit Rates**: Redis performance and memory usage
- **Search Analytics**: Elasticsearch query performance and index health
- **Application Metrics**: Request latency, error rates, throughput

### Data Relationships

```mermaid
erDiagram
    OBJECTS ||--o{ OBJECT_INSTANCES : defines
    OBJECT_INSTANCES ||--o{ OBJECT_RELATIONSHIPS : participates_in
    USERS ||--o{ OBJECT_INSTANCES : creates
    USERS ||--o{ USER_ROLES : has
    ROLES ||--o{ USER_ROLES : assigned_to
    ROLES ||--o{ ROLE_PERMISSIONS : has
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : granted_by
    USERS ||--o{ AUDIT_LOGS : generates
    OBJECTS ||--o{ UI_LAYOUTS : configured_by
    
    OBJECTS {
        uuid id PK
        string name UK
        string display_name
        jsonb schema_definition
        integer version
        boolean is_active
        timestamp created_at
        uuid created_by FK
    }
    
    OBJECT_INSTANCES {
        uuid id PK
        string object_type FK
        jsonb data
        timestamp created_at
        uuid created_by FK
        uuid updated_by FK
    }
    
    USERS {
        uuid id PK
        string username UK
        string email UK
        string password_hash
        boolean is_active
        timestamp last_login_at
    }
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Before defining the correctness properties, I need to analyze the acceptance criteria to determine which ones are testable through property-based testing.

### Property Reflection

After analyzing all acceptance criteria, I identified several properties that can be consolidated to eliminate redundancy:

- Schema validation properties (1.6, 2.1, 7.1) can be combined into comprehensive validation testing
- Data integrity properties (2.4, 7.4, 8.2) all relate to maintaining consistency during operations
- Audit logging properties (4.5, 9.1, 9.3) test different aspects of the same audit system
- UI rendering properties (6.3, 6.5, 11.1) test interface updates and rendering
- Permission enforcement properties (4.2, 4.3, 4.4) test different aspects of RBAC

The following properties provide unique validation value after consolidation:

### Correctness Properties

Property 1: **Object Schema Validation Consistency**
*For any* object schema and instance data, when validating the instance against the schema, the validation result should be consistent regardless of the validation context (creation, update, or bulk import)
**Validates: Requirements 1.6, 2.1, 7.1**

Property 2: **Dynamic Object Creation Completeness**
*For any* valid object definition with supported field types, creating the object should result in a stored schema that supports all specified field types and validation rules
**Validates: Requirements 1.1, 1.2, 1.3**

Property 3: **Schema Evolution Data Preservation**
*For any* object schema modification, existing instance data should remain accessible through the system even when fields are removed or data types are changed
**Validates: Requirements 1.4, 1.5**

Property 4: **Referential Integrity Enforcement**
*For any* object relationship configuration, the system should maintain referential integrity across all CRUD operations and prevent orphaned records according to the cascade rules
**Validates: Requirements 3.2, 3.3, 7.5**

Property 5: **RBAC Permission Enforcement**
*For any* user role and permission combination, access to objects and operations should be enforced consistently across all system interfaces (UI and API)
**Validates: Requirements 4.2, 4.3, 4.4**

Property 6: **API Response Consistency**
*For any* valid API request, the response format should follow consistent JSON structure with appropriate HTTP status codes regardless of the underlying microservice
**Validates: Requirements 5.4, 5.1**

Property 7: **Data Integrity During Concurrent Operations**
*For any* set of concurrent operations on the same object instances, the final data state should be consistent and no data corruption should occur
**Validates: Requirements 2.4, 7.4, 8.2**

Property 8: **Comprehensive Audit Trail**
*For any* system operation that modifies data or configuration, an immutable audit log entry should be created with complete operation details
**Validates: Requirements 4.5, 9.1, 9.2, 9.3**

Property 9: **UI Configuration Consistency**
*For any* layout configuration change, the user interface should immediately reflect the changes without data loss or display corruption
**Validates: Requirements 6.3, 6.5, 11.1**

Property 10: **Search and Filter Functionality**
*For any* object type and filter criteria combination, the search results should include all instances that match the criteria and exclude all instances that don't
**Validates: Requirements 2.3, 9.4**

Property 11: **Error Handling and Recovery**
*For any* system error or failure scenario, the system should provide appropriate error messages and maintain data consistency without exposing sensitive information
**Validates: Requirements 10.1, 10.2, 10.4**

Property 12: **User Preference Persistence**
*For any* user interface customization or preference setting, the configuration should persist across user sessions and be restored correctly
**Validates: Requirements 6.6, 11.4**

## Error Handling

### Error Categories and Handling Strategies

#### 1. Validation Errors
- **Schema Validation Failures**: Return HTTP 400 with detailed field-level error messages
- **Business Rule Violations**: Return HTTP 422 with specific rule violation details
- **Data Type Conversion Errors**: Return HTTP 400 with conversion failure explanations

#### 2. Authentication and Authorization Errors
- **Authentication Failures**: Return HTTP 401 with generic "Invalid credentials" message
- **Authorization Failures**: Return HTTP 403 with "Insufficient permissions" message
- **Token Expiration**: Return HTTP 401 with token refresh instructions

#### 3. System Errors
- **Database Connection Failures**: Return HTTP 503 with "Service temporarily unavailable"
- **Microservice Communication Failures**: Implement circuit breaker pattern with fallback responses
- **Resource Exhaustion**: Return HTTP 429 with retry-after headers

#### 4. Data Integrity Errors
- **Referential Integrity Violations**: Return HTTP 409 with relationship conflict details
- **Unique Constraint Violations**: Return HTTP 409 with duplicate field information
- **Concurrent Modification**: Return HTTP 409 with optimistic locking conflict details

### Error Response Format
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "One or more fields contain invalid data",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format",
        "code": "INVALID_FORMAT"
      }
    ],
    "timestamp": "2024-01-15T10:30:00Z",
    "requestId": "req_123456789"
  }
}
```

### Retry and Recovery Mechanisms

#### Automatic Retry Strategy
- **Transient Failures**: Exponential backoff with jitter (1s, 2s, 4s, 8s max)
- **Rate Limiting**: Respect retry-after headers from upstream services
- **Circuit Breaker**: Open circuit after 5 consecutive failures, half-open after 30s

#### Data Recovery Procedures
- **Schema Migration Rollback**: Maintain schema version history for rollback capability
- **Instance Data Recovery**: Soft delete with configurable retention period
- **Audit Log Integrity**: Write-ahead logging with checksum verification

## Testing Strategy

### Dual Testing Approach

The system will employ both unit testing and property-based testing to ensure comprehensive coverage:

**Unit Tests** focus on:
- Specific examples and edge cases
- Integration points between microservices
- Error conditions and boundary values
- API contract validation

**Property-Based Tests** focus on:
- Universal properties that hold for all inputs
- Comprehensive input coverage through randomization
- System behavior verification across large input spaces
- Correctness properties defined in this design document

### Technology-Specific Testing Configuration

#### Golang Services Testing
**Technology Stack**: 
- **Unit Testing**: Go's built-in `testing` package with `testify` for assertions
- **Property-Based Testing**: `gopter` library for property-based testing
- **Integration Testing**: `httptest` for HTTP endpoint testing
- **Mocking**: `gomock` for interface mocking

**Test Configuration**: Minimum 100 iterations per property test

**Example Property Test Structure**:
```go
// Feature: mini-crm-cdp-platform, Property 1: Object Schema Validation Consistency
func TestObjectSchemaValidationConsistency(t *testing.T) {
    parameters := gopter.DefaultTestParameters()
    parameters.MinSuccessfulTests = 100
    
    properties := gopter.NewProperties(parameters)
    
    properties.Property("schema validation is consistent across contexts", prop.ForAll(
        func(schema ObjectSchema, instanceData map[string]interface{}) bool {
            createValidation := validateOnCreate(schema, instanceData)
            updateValidation := validateOnUpdate(schema, instanceData)
            bulkValidation := validateOnBulkImport(schema, instanceData)
            
            // All validation contexts should return the same result
            return createValidation.IsValid == updateValidation.IsValid &&
                   updateValidation.IsValid == bulkValidation.IsValid
        },
        genObjectSchema(),
        genInstanceData(),
    ))
    
    properties.TestingRun(t)
}
```

#### .NET Core Services Testing
**Technology Stack**:
- **Unit Testing**: xUnit with FluentAssertions for readable assertions
- **Property-Based Testing**: FsCheck for property-based testing
- **Integration Testing**: ASP.NET Core TestHost for integration testing
- **Mocking**: Moq for interface mocking

**Test Configuration**: Minimum 100 iterations per property test

**Example Property Test Structure**:
```csharp
// Feature: mini-crm-cdp-platform, Property 5: RBAC Permission Enforcement
[Property]
public Property RBACPermissionEnforcementConsistency()
{
    return Prop.ForAll<User, string, string>((user, resource, action) =>
    {
        var uiPermissionCheck = _authorizationService.AuthorizeAsync(user.ToPrincipal(), resource, action).Result;
        var apiPermissionCheck = _apiAuthorizationService.HasPermissionAsync(user.Id, resource, action).Result;
        
        // UI and API authorization should return the same result
        return uiPermissionCheck == apiPermissionCheck;
    }).When((user, resource, action) => 
        !string.IsNullOrEmpty(resource) && !string.IsNullOrEmpty(action));
}
```

### Cross-Service Integration Testing

**API Contract Testing**:
- Use Pact for consumer-driven contract testing between Golang and .NET Core services
- Automated contract verification in CI/CD pipeline
- Schema validation for all inter-service communication

**End-to-End Testing**:
- Docker Compose for local testing environment
- Kubernetes testing with Helm charts
- Automated testing with realistic data volumes

### Performance Testing Requirements

**Load Testing Targets**:
- 1000 concurrent users for peak load scenarios
- Sub-200ms response time for simple CRUD operations
- 99th percentile response time under 1 second
- Database query optimization for datasets up to 1 million records

**Technology-Specific Performance Testing**:
- **Golang**: Use `go test -bench` for benchmark testing and `pprof` for profiling
- **.NET Core**: Use BenchmarkDotNet for performance benchmarking and Application Insights for monitoring

**Monitoring and Observability**:
- Distributed tracing with OpenTelemetry across both Golang and .NET Core services
- Prometheus metrics collection from both technology stacks
- Structured logging with correlation IDs for request tracing
- Grafana dashboards for performance monitoring
- Automated alerting for performance degradation