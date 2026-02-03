# Keycloak Setup for Mini CRM/CDP Platform

This directory contains the Keycloak configuration and setup scripts for the Mini CRM/CDP Platform's identity and access management system.

## Overview

Keycloak serves as the central identity provider for the Mini CRM/CDP Platform, providing:

- **Single Sign-On (SSO)** across all microservices
- **Role-Based Access Control (RBAC)** with fine-grained permissions
- **External Identity Provider Integration** (LDAP, SAML, OAuth)
- **Multi-Factor Authentication (MFA)** support
- **Brute Force Protection** and account lockout
- **Comprehensive Audit Logging** for security events

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Client    │    │  Mobile Client  │    │  API Client     │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌─────────────▼─────────────┐
                    │       Keycloak           │
                    │   (Identity Provider)    │
                    └─────────────┬─────────────┘
                                 │
          ┌──────────────────────┼──────────────────────┐
          │                      │                      │
┌─────────▼───────┐    ┌─────────▼───────┐    ┌─────────▼───────┐
│ Object Mgmt     │    │ User Mgmt       │    │ UI Config       │
│ Service         │    │ Service         │    │ Service         │
│ (Golang)        │    │ (.NET Core)     │    │ (.NET Core)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Files Structure

```
keycloak/
├── README.md                 # This file
├── Dockerfile               # Keycloak container configuration
├── realm-config.json        # CRM realm configuration
├── init-keycloak-db.sql     # Database initialization script
├── setup-keycloak.sh        # Automated setup script
├── validate-keycloak.sh     # Validation and testing script
└── themes/                  # Custom themes (created in task 2.3)
    └── crm-theme/
```

## Quick Start

### 1. Prerequisites

- Docker and Docker Compose installed
- PostgreSQL database running (from database setup)
- Network connectivity to `crm_network`

### 2. Deploy Keycloak

```bash
# Run the automated setup script
./setup-keycloak.sh

# Or manually using Docker Compose
cd ../database
docker-compose up -d keycloak
```

### 3. Validate Setup

```bash
# Run validation tests
./validate-keycloak.sh
```

### 4. Access Keycloak

- **Admin Console**: http://localhost:8080/admin/
- **CRM Realm**: http://localhost:8080/realms/crm
- **Admin Credentials**: admin / keycloak_admin_password_change_me

## Configuration Details

### Realm Configuration

The CRM realm is configured with:

- **Realm Name**: `crm`
- **Display Name**: Mini CRM/CDP Platform
- **SSL Required**: External requests only
- **Login Settings**:
  - Email login enabled
  - User registration disabled (admin-managed)
  - Remember me enabled
  - Email verification required

### Security Settings

- **Brute Force Protection**: Enabled
  - Max failures: 5 attempts
  - Wait increment: 60 seconds
  - Max wait time: 900 seconds (15 minutes)
- **Password Policy**: 
  - Minimum 8 characters
  - At least 1 digit, 1 lowercase, 1 uppercase, 1 special character
  - Cannot be username or email
  - Password history: 5 passwords
- **Session Settings**:
  - SSO session idle: 30 minutes
  - SSO session max: 10 hours
  - Access token lifespan: 5 minutes

### Clients Configuration

#### CRM API Client (`crm-api`)
- **Client ID**: `crm-api`
- **Client Secret**: `crm-api-secret-change-me`
- **Access Type**: Confidential
- **Service Accounts**: Enabled
- **Authorization**: Enabled
- **Valid Redirect URIs**: `http://localhost:8080/*`

#### CRM Web Client (`crm-web`)
- **Client ID**: `crm-web`
- **Client Secret**: `crm-web-secret-change-me`
- **Access Type**: Confidential
- **Standard Flow**: Enabled
- **Valid Redirect URIs**: `http://localhost:3000/*`, `https://crm.company.com/*`

### Default Roles

- **admin**: System administrator with full access
- **manager**: Manager with elevated permissions
- **user**: Regular user with basic permissions
- **readonly**: Read-only access to system data

### Test Users

| Username | Email | Password | Role | Status |
|----------|-------|----------|------|--------|
| admin | admin@company.com | admin123! | admin | Temporary password |
| manager | manager@company.com | manager123! | manager | Temporary password |
| user | user@company.com | user123! | user | Temporary password |

**Note**: All test users have temporary passwords and must change them on first login.

## Database Configuration

Keycloak uses a dedicated PostgreSQL database:

- **Database Name**: `keycloak`
- **Username**: `keycloak`
- **Password**: `keycloak_password_change_me`
- **Host**: `postgres-primary:5432`

## Environment Variables

Key environment variables for Keycloak configuration:

```bash
# Admin Configuration
KEYCLOAK_ADMIN=admin
KEYCLOAK_ADMIN_PASSWORD=keycloak_admin_password_change_me

# Database Configuration
KC_DB=postgres
KC_DB_URL=jdbc:postgresql://postgres-primary:5432/keycloak
KC_DB_USERNAME=keycloak
KC_DB_PASSWORD=keycloak_password_change_me

# Network Configuration
KC_HOSTNAME=localhost
KC_HTTP_ENABLED=true
KC_PROXY=edge

# Security and Performance
KC_HEALTH_ENABLED=true
KC_METRICS_ENABLED=true
```

## API Endpoints

### OpenID Connect Endpoints

- **Authorization**: `http://localhost:8080/realms/crm/protocol/openid-connect/auth`
- **Token**: `http://localhost:8080/realms/crm/protocol/openid-connect/token`
- **UserInfo**: `http://localhost:8080/realms/crm/protocol/openid-connect/userinfo`
- **Logout**: `http://localhost:8080/realms/crm/protocol/openid-connect/logout`
- **JWKS**: `http://localhost:8080/realms/crm/protocol/openid-connect/certs`

### Admin API Endpoints

- **Realms**: `http://localhost:8080/admin/realms`
- **Users**: `http://localhost:8080/admin/realms/crm/users`
- **Clients**: `http://localhost:8080/admin/realms/crm/clients`
- **Roles**: `http://localhost:8080/admin/realms/crm/roles`

## Integration Examples

### Golang Service Integration

```go
import (
    "github.com/coreos/go-oidc/v3/oidc"
    "golang.org/x/oauth2"
)

// Configure OIDC provider
provider, err := oidc.NewProvider(ctx, "http://localhost:8080/realms/crm")
config := oauth2.Config{
    ClientID:     "crm-api",
    ClientSecret: "crm-api-secret-change-me",
    Endpoint:     provider.Endpoint(),
    Scopes:       []string{oidc.ScopeOpenID, "profile", "email", "roles"},
}
```

### .NET Core Service Integration

```csharp
services.AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
    .AddJwtBearer(options =>
    {
        options.Authority = "http://localhost:8080/realms/crm";
        options.Audience = "crm-api";
        options.RequireHttpsMetadata = false; // Only for development
    });
```

## Monitoring and Health Checks

### Health Endpoints

- **Ready**: `http://localhost:8080/health/ready`
- **Live**: `http://localhost:8080/health/live`
- **Metrics**: `http://localhost:8080/metrics`

### Logging

Keycloak logs are available in:
- Container logs: `docker logs mini-crm-keycloak`
- Volume logs: `keycloak_logs` volume

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   ```bash
   # Check PostgreSQL is running
   docker ps | grep postgres
   
   # Check database exists
   docker exec mini-crm-postgres-primary psql -U crm_user -l
   ```

2. **Keycloak Won't Start**
   ```bash
   # Check container logs
   docker logs mini-crm-keycloak
   
   # Restart container
   docker-compose restart keycloak
   ```

3. **Realm Import Failed**
   ```bash
   # Check realm configuration
   docker exec mini-crm-keycloak cat /opt/keycloak/data/import/realm-config.json
   
   # Manual realm import
   docker exec mini-crm-keycloak /opt/keycloak/bin/kc.sh import --file /opt/keycloak/data/import/realm-config.json
   ```

### Validation Commands

```bash
# Test basic connectivity
curl -f http://localhost:8080/health/ready

# Test realm accessibility
curl -f http://localhost:8080/realms/crm

# Test OpenID configuration
curl -f http://localhost:8080/realms/crm/.well-known/openid_configuration
```

## Security Considerations

### Production Deployment

1. **Change Default Passwords**
   - Update all default passwords in environment variables
   - Use strong, randomly generated passwords

2. **Enable HTTPS**
   - Configure SSL certificates
   - Set `KC_HOSTNAME_STRICT_HTTPS=true`
   - Update client redirect URIs to use HTTPS

3. **Network Security**
   - Use internal networks for database connections
   - Implement proper firewall rules
   - Consider using a reverse proxy

4. **Database Security**
   - Use encrypted connections to PostgreSQL
   - Implement database backup and recovery
   - Regular security updates

### Compliance

- **GDPR**: Configure data retention policies
- **SOX**: Enable comprehensive audit logging
- **PCI DSS**: Implement additional security controls for payment data

## Next Steps

After completing this task (2.1), proceed to:

1. **Task 2.2**: Configure external identity providers (LDAP, SAML, OAuth)
2. **Task 2.3**: Set up custom themes and branding
3. **Integration**: Configure microservices to use Keycloak authentication

## Support

For issues and questions:
- Check the troubleshooting section above
- Review Keycloak logs: `docker logs mini-crm-keycloak`
- Validate configuration: `./validate-keycloak.sh`
- Keycloak Documentation: https://www.keycloak.org/documentation