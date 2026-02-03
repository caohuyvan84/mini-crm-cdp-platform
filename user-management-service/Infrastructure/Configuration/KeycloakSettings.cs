namespace UserManagementService.Infrastructure.Configuration;

/// <summary>
/// Configuration settings for Keycloak integration
/// </summary>
public class KeycloakSettings
{
    /// <summary>
    /// Keycloak authority URL (realm URL)
    /// </summary>
    public string Authority { get; set; } = string.Empty;

    /// <summary>
    /// Client ID for this service in Keycloak
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// Client secret for this service in Keycloak
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;

    /// <summary>
    /// Whether to require HTTPS metadata
    /// </summary>
    public bool RequireHttpsMetadata { get; set; } = true;

    /// <summary>
    /// Base URL for Keycloak server
    /// </summary>
    public string BaseUrl { get; set; } = string.Empty;

    /// <summary>
    /// Admin username for Keycloak management operations
    /// </summary>
    public string AdminUsername { get; set; } = string.Empty;

    /// <summary>
    /// Admin password for Keycloak management operations
    /// </summary>
    public string AdminPassword { get; set; } = string.Empty;

    /// <summary>
    /// Realm name in Keycloak
    /// </summary>
    public string Realm { get; set; } = "crm";

    /// <summary>
    /// Token endpoint URL
    /// </summary>
    public string TokenEndpoint => $"{Authority}/protocol/openid-connect/token";

    /// <summary>
    /// User info endpoint URL
    /// </summary>
    public string UserInfoEndpoint => $"{Authority}/protocol/openid-connect/userinfo";

    /// <summary>
    /// Admin API base URL
    /// </summary>
    public string AdminApiUrl => $"{BaseUrl}/admin/realms/{Realm}";
}