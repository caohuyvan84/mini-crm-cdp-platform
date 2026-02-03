# External Identity Providers Configuration

This document provides detailed instructions for configuring external identity providers with Keycloak for the Mini CRM/CDP Platform.

## Overview

The platform supports multiple external identity providers to enable Single Sign-On (SSO) and centralized user management:

- **LDAP/Active Directory**: Enterprise directory services
- **SAML**: Security Assertion Markup Language providers
- **OAuth 2.0/OpenID Connect**: Google, Microsoft, and other OAuth providers

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   LDAP/AD       │    │   SAML IdP      │    │   OAuth IdP     │
│   Directory     │    │   Provider      │    │   (Google/MS)   │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌─────────────▼─────────────┐
                    │       Keycloak           │
                    │   Identity Broker        │
                    └─────────────┬─────────────┘
                                 │
                    ┌─────────────▼─────────────┐
                    │    CRM Applications      │
                    │   (Web, Mobile, API)     │
                    └─────────────────────────────┘
```

## LDAP/Active Directory Integration

### Configuration

The LDAP configuration supports both OpenLDAP and Microsoft Active Directory:

#### Connection Settings
- **Connection URL**: `ldap://ldap.company.com:389` or `ldaps://ldap.company.com:636`
- **Bind DN**: Service account for Keycloak (e.g., `cn=keycloak,ou=service-accounts,dc=company,dc=com`)
- **Users DN**: Base DN for users (e.g., `ou=users,dc=company,dc=com`)
- **Search Scope**: One Level or Subtree

#### User Attributes Mapping
- **Username**: `uid` (OpenLDAP) or `sAMAccountName` (AD)
- **Email**: `mail`
- **First Name**: `givenName`
- **Last Name**: `sn`
- **Department**: `department`
- **Employee Number**: `employeeNumber`

#### Group/Role Mapping
- **Groups DN**: `ou=groups,dc=company,dc=com`
- **Group Object Class**: `groupOfNames` (OpenLDAP) or `group` (AD)
- **Membership Attribute**: `member`

### Setup Instructions

1. **Create Service Account**
   ```ldif
   dn: cn=keycloak,ou=service-accounts,dc=company,dc=com
   objectClass: inetOrgPerson
   cn: keycloak
   sn: Service Account
   uid: keycloak
   userPassword: {SSHA}your-secure-password
   ```

2. **Configure Keycloak**
   ```bash
   # Run the configuration script
   ./configure-identity-providers.sh
   
   # Or manually configure via Admin Console
   # Realm Settings > User Federation > Add provider > ldap
   ```

3. **Test Connection**
   ```bash
   # Test LDAP connectivity
   ldapsearch -x -H ldap://ldap.company.com:389 \
     -D "cn=keycloak,ou=service-accounts,dc=company,dc=com" \
     -W -b "ou=users,dc=company,dc=com" "(uid=*)"
   ```

### Synchronization

- **Full Sync**: Daily at 2 AM (configurable)
- **Changed Users Sync**: Every hour
- **Import Mode**: Import users on first login
- **Edit Mode**: Read-only (users managed in LDAP)

## SAML Identity Provider Integration

### Configuration

SAML integration supports enterprise identity providers like ADFS, Okta, and Ping Identity.

#### Required Information
- **Entity ID**: Unique identifier for the SAML provider
- **SSO Service URL**: SAML authentication endpoint
- **SLO Service URL**: Single logout endpoint (optional)
- **Signing Certificate**: X.509 certificate for signature validation

#### Attribute Mapping
- **Name ID**: Persistent identifier
- **Email**: `http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress`
- **First Name**: `http://schemas.xmlsoap.org/ws/2005/05/identity/claims/givenname`
- **Last Name**: `http://schemas.xmlsoap.org/ws/2005/05/identity/claims/surname`
- **Groups**: `http://schemas.microsoft.com/ws/2008/06/identity/claims/groups`

### Setup Instructions

1. **Configure SAML Provider**
   - Update `identity-providers/saml-config.json` with your provider details
   - Replace the signing certificate with your provider's certificate
   - Update SSO and SLO URLs

2. **Register Keycloak with SAML Provider**
   - **Entity ID**: `http://localhost:8080/realms/crm`
   - **ACS URL**: `http://localhost:8080/realms/crm/broker/company-saml/endpoint`
   - **SLO URL**: `http://localhost:8080/realms/crm/broker/company-saml/endpoint/logout_response`

3. **Test SAML Flow**
   ```bash
   # Access SAML login URL
   curl -I "http://localhost:8080/realms/crm/broker/company-saml/login"
   ```

### SAML Metadata

Keycloak provides SAML metadata for your identity provider:
```
http://localhost:8080/realms/crm/broker/company-saml/endpoint/descriptor
```

## OAuth 2.0/OpenID Connect Integration

### Google OAuth Configuration

#### Prerequisites
1. Create a Google Cloud Project
2. Enable Google+ API
3. Create OAuth 2.0 credentials

#### Configuration Steps
1. **Google Cloud Console**
   - Go to APIs & Services > Credentials
   - Create OAuth 2.0 Client ID
   - Add authorized redirect URI: `http://localhost:8080/realms/crm/broker/google/endpoint`

2. **Update Configuration**
   ```json
   {
     "clientId": "your-google-client-id.apps.googleusercontent.com",
     "clientSecret": "your-google-client-secret",
     "hostedDomain": "company.com"
   }
   ```

3. **Domain Restriction**
   - Set `hostedDomain` to restrict to your organization's domain
   - Users must have email addresses from the specified domain

### Microsoft OAuth Configuration

#### Prerequisites
1. Azure AD tenant
2. App registration in Azure portal
3. API permissions configured

#### Configuration Steps
1. **Azure Portal**
   - Go to Azure Active Directory > App registrations
   - Create new registration
   - Add redirect URI: `http://localhost:8080/realms/crm/broker/microsoft/endpoint`

2. **Update Configuration**
   ```json
   {
     "clientId": "your-microsoft-application-id",
     "clientSecret": "your-microsoft-client-secret",
     "tenant": "your-tenant-id-or-common"
   }
   ```

3. **API Permissions**
   - Microsoft Graph: `User.Read`
   - Microsoft Graph: `email`
   - Microsoft Graph: `openid`
   - Microsoft Graph: `profile`

## User Flow Configuration

### First Broker Login Flow

When users authenticate via external providers for the first time:

1. **User Info Verification**: Verify email and basic profile information
2. **Account Linking**: Link external account to existing Keycloak user (if email matches)
3. **User Creation**: Create new user if no existing account found
4. **Role Assignment**: Assign default roles based on provider and attributes

### Attribute Mapping

Configure how external provider attributes map to Keycloak user attributes:

```json
{
  "mappers": [
    {
      "name": "email",
      "mapperType": "oidc-user-attribute-mapper",
      "config": {
        "claim": "email",
        "user.attribute": "email"
      }
    },
    {
      "name": "department",
      "mapperType": "oidc-user-attribute-mapper",
      "config": {
        "claim": "department",
        "user.attribute": "department"
      }
    }
  ]
}
```

## Security Considerations

### LDAP Security
- Use LDAPS (LDAP over SSL) for production
- Implement connection pooling with authentication
- Use dedicated service account with minimal privileges
- Regular password rotation for service accounts

### SAML Security
- Validate SAML assertions signatures
- Use encrypted assertions for sensitive data
- Implement proper certificate management
- Configure appropriate session timeouts

### OAuth Security
- Use HTTPS for all redirect URIs in production
- Implement PKCE for public clients
- Regular rotation of client secrets
- Monitor for suspicious authentication patterns

## Monitoring and Troubleshooting

### Logging Configuration

Enable detailed logging for identity provider operations:

```bash
# Keycloak container logs
docker logs mini-crm-keycloak -f

# Filter for identity provider events
docker logs mini-crm-keycloak 2>&1 | grep -i "identity.provider"
```

### Common Issues

#### LDAP Connection Issues
```bash
# Test LDAP connectivity
ldapsearch -x -H ldap://ldap.company.com:389 \
  -D "cn=keycloak,ou=service-accounts,dc=company,dc=com" \
  -W -b "dc=company,dc=com" "(objectClass=*)"

# Check Keycloak logs for LDAP errors
docker logs mini-crm-keycloak 2>&1 | grep -i ldap
```

#### SAML Issues
- Verify signing certificate is correct
- Check clock synchronization between systems
- Validate SAML assertion format
- Ensure proper attribute mapping

#### OAuth Issues
- Verify client ID and secret
- Check redirect URI configuration
- Ensure proper scopes are requested
- Validate token endpoint responses

### Health Checks

Monitor identity provider health:

```bash
# Check provider status via Admin API
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  "http://localhost:8080/admin/realms/crm/identity-provider/instances"

# Test provider login endpoints
curl -I "http://localhost:8080/realms/crm/broker/google/login"
curl -I "http://localhost:8080/realms/crm/broker/microsoft/login"
curl -I "http://localhost:8080/realms/crm/broker/company-saml/login"
```

## Testing SSO Flows

### Manual Testing

1. **LDAP/AD Testing**
   ```bash
   # Test user authentication
   curl -X POST "http://localhost:8080/realms/crm/protocol/openid-connect/token" \
     -H "Content-Type: application/x-www-form-urlencoded" \
     -d "grant_type=password" \
     -d "client_id=crm-web" \
     -d "client_secret=crm-web-secret-change-me" \
     -d "username=ldap-user@company.com" \
     -d "password=user-password"
   ```

2. **OAuth Testing**
   - Navigate to: `http://localhost:8080/realms/crm/broker/google/login`
   - Complete OAuth flow
   - Verify user creation in Keycloak

3. **SAML Testing**
   - Navigate to: `http://localhost:8080/realms/crm/broker/company-saml/login`
   - Complete SAML authentication
   - Verify assertion processing

### Automated Testing

Create test scripts for continuous validation:

```bash
#!/bin/bash
# Test all identity providers
./validate-identity-providers.sh

# Expected output:
# ✅ LDAP provider accessible
# ✅ SAML provider accessible  
# ✅ Google OAuth provider accessible
# ✅ Microsoft OAuth provider accessible
```

## Production Deployment

### Environment-Specific Configuration

#### Development
- HTTP endpoints acceptable
- Self-signed certificates for testing
- Relaxed security policies

#### Staging
- HTTPS required for external providers
- Valid SSL certificates
- Production-like security policies

#### Production
- HTTPS mandatory for all endpoints
- Valid SSL certificates from trusted CA
- Strict security policies and monitoring
- Regular security audits

### Configuration Management

Store sensitive configuration in environment variables or secrets management:

```bash
# Environment variables
export LDAP_BIND_PASSWORD="secure-ldap-password"
export GOOGLE_CLIENT_SECRET="secure-google-secret"
export MICROSOFT_CLIENT_SECRET="secure-microsoft-secret"
export SAML_SIGNING_CERT="$(cat saml-cert.pem)"
```

### Backup and Recovery

- Regular backup of Keycloak database
- Export realm configuration
- Document identity provider configurations
- Test disaster recovery procedures

## Compliance and Audit

### Audit Logging

Enable comprehensive audit logging for identity provider events:

- User authentication events
- Account linking activities
- Attribute synchronization
- Provider configuration changes

### Compliance Requirements

#### GDPR
- User consent for data processing
- Right to data portability
- Right to be forgotten

#### SOX
- Segregation of duties
- Change management processes
- Regular access reviews

#### HIPAA (if applicable)
- Encryption in transit and at rest
- Access logging and monitoring
- Business associate agreements

## Support and Maintenance

### Regular Tasks

- Monitor identity provider health
- Review authentication logs
- Update certificates before expiration
- Synchronize user attributes
- Review and update role mappings

### Troubleshooting Resources

- Keycloak Admin Console: `http://localhost:8080/admin/`
- Server logs: `docker logs mini-crm-keycloak`
- Identity provider documentation
- Community forums and support

### Contact Information

For technical support:
- Internal IT team: it-support@company.com
- Keycloak community: https://www.keycloak.org/community
- Identity provider support channels