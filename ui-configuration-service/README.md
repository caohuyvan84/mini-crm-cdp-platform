# UI Configuration Service

The UI Configuration Service is a .NET Core microservice that manages user interface layouts and user preferences for the Mini CRM/CDP No-Code Platform. It provides APIs for creating, managing, and retrieving UI configurations and user-specific preferences.

## Features

- **Layout Management**: Create and manage UI layouts for different object types
- **Role-Based Layouts**: Support for role-specific layout configurations
- **User Preferences**: Store and retrieve user-specific UI preferences
- **Caching**: Redis-based caching for improved performance
- **Validation**: Comprehensive input validation using FluentValidation
- **Health Checks**: Built-in health monitoring endpoints

## Technology Stack

- **.NET 8.0**: Latest .NET framework for high performance
- **ASP.NET Core**: Web API framework
- **Entity Framework Core**: ORM with PostgreSQL support
- **Redis**: Distributed caching
- **AutoMapper**: Object-to-object mapping
- **FluentValidation**: Input validation
- **Serilog**: Structured logging

## API Endpoints

### Layout Management

- `GET /api/v1/ui/layouts/{id}` - Get layout by ID
- `GET /api/v1/ui/layouts/{objectType}/{name}` - Get layout by object type and name
- `GET /api/v1/ui/layouts/{objectType}/default` - Get default layout for object type
- `GET /api/v1/ui/layouts?objectType={type}&role={role}` - Get layouts for object type and role
- `POST /api/v1/ui/layouts` - Create new layout
- `PUT /api/v1/ui/layouts/{id}` - Update layout
- `DELETE /api/v1/ui/layouts/{id}` - Delete layout
- `POST /api/v1/ui/layouts/{id}/set-default` - Set layout as default

### User Preferences

- `GET /api/v1/ui/preferences/{userId}` - Get all user preferences
- `GET /api/v1/ui/preferences/{userId}/{objectType}/{preferenceType}` - Get specific preference
- `POST /api/v1/ui/preferences` - Create or update preference
- `PUT /api/v1/ui/preferences/{userId}/{objectType}/{preferenceType}` - Update preference
- `DELETE /api/v1/ui/preferences/{userId}/{objectType}/{preferenceType}` - Delete preference
- `GET /api/v1/ui/preferences/{userId}/{objectType}/columns` - Get column preferences
- `GET /api/v1/ui/preferences/{userId}/{objectType}/sort` - Get sort preferences
- `GET /api/v1/ui/preferences/{userId}/{objectType}/filters` - Get filter preferences
- `POST /api/v1/ui/preferences/{userId}/sync` - Synchronize preferences

### Health Monitoring

- `GET /api/v1/health` - Basic health check
- `GET /api/v1/health/detailed` - Detailed health check with dependencies

## Configuration

### Database Connection

```json
{
  "ConnectionStrings": {
    "DefaultConnection": "Host=localhost;Database=ui_configuration_db;Username=postgres;Password=postgres"
  }
}
```

### Redis Configuration

```json
{
  "ConnectionStrings": {
    "Redis": "localhost:6379"
  }
}
```

## Running the Service

### Prerequisites

- .NET 8.0 SDK
- PostgreSQL database
- Redis server

### Development

```bash
# Restore dependencies
dotnet restore

# Run the service
dotnet run

# Run with specific environment
dotnet run --environment Development
```

### Docker

```bash
# Build Docker image
docker build -t ui-configuration-service .

# Run container
docker run -p 8080:8080 ui-configuration-service
```

## Data Models

### UI Layout

Represents a UI layout configuration for an object type:

```json
{
  "id": "guid",
  "objectType": "string",
  "name": "string",
  "isDefault": "boolean",
  "sections": [
    {
      "title": "string",
      "fields": [
        {
          "fieldName": "string",
          "displayName": "string",
          "width": "number",
          "required": "boolean",
          "readOnly": "boolean"
        }
      ]
    }
  ],
  "applicableRoles": ["string"]
}
```

### User Preference

Represents user-specific UI preferences:

```json
{
  "id": "guid",
  "userId": "guid",
  "objectType": "string",
  "preferenceType": "string",
  "preferenceData": {
    "key": "value"
  }
}
```

## Supported Preference Types

- `column_visibility`: Column display preferences
- `sort_order`: Default sorting preferences
- `filter_settings`: Saved filter configurations
- `page_size`: Pagination preferences
- `theme_settings`: UI theme preferences
- `layout_preferences`: Layout-specific preferences

## Caching Strategy

The service implements a multi-layer caching strategy:

- **Layout Cache**: 30 minutes TTL for individual layouts
- **Preference Cache**: 2 hours TTL for user preferences
- **List Cache**: 15 minutes TTL for layout lists

Cache keys follow the pattern:
- `layout:{id}` - Individual layout
- `layout:default:{objectType}` - Default layout
- `preferences:user:{userId}` - User preferences
- `preference:{userId}:{objectType}:{preferenceType}` - Specific preference

## Error Handling

The service provides consistent error responses:

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable message",
    "details": [
      {
        "field": "fieldName",
        "message": "Field specific error"
      }
    ],
    "timestamp": "2024-01-01T00:00:00Z"
  }
}
```

## Logging

Structured logging is implemented using Serilog with the following log levels:

- **Information**: Normal operations
- **Warning**: Validation failures, not found scenarios
- **Error**: Exceptions and system errors
- **Debug**: Detailed debugging information (Development only)

## Performance Considerations

- Database queries are optimized with proper indexing
- Redis caching reduces database load
- Pagination is implemented for large datasets
- Connection pooling is configured for database connections
- Async/await patterns are used throughout for better scalability