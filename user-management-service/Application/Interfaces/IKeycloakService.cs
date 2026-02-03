using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for Keycloak integration operations
/// </summary>
public interface IKeycloakService
{
    /// <summary>
    /// Authenticates with Keycloak using username and password
    /// </summary>
    Task<KeycloakTokenResponse?> AuthenticateAsync(string username, string password);

    /// <summary>
    /// Refreshes access token using refresh token
    /// </summary>
    Task<KeycloakTokenResponse?> RefreshTokenAsync(string refreshToken);

    /// <summary>
    /// Validates access token with Keycloak
    /// </summary>
    Task<bool> ValidateTokenAsync(string accessToken);

    /// <summary>
    /// Gets user information from Keycloak
    /// </summary>
    Task<KeycloakUserInfo?> GetUserInfoAsync(string accessToken);

    /// <summary>
    /// Creates a user in Keycloak
    /// </summary>
    Task<string?> CreateUserAsync(CreateKeycloakUserRequest request);

    /// <summary>
    /// Updates a user in Keycloak
    /// </summary>
    Task<bool> UpdateUserAsync(string keycloakUserId, UpdateKeycloakUserRequest request);

    /// <summary>
    /// Deletes a user from Keycloak
    /// </summary>
    Task<bool> DeleteUserAsync(string keycloakUserId);

    /// <summary>
    /// Gets user by ID from Keycloak
    /// </summary>
    Task<KeycloakUser?> GetUserByIdAsync(string keycloakUserId);

    /// <summary>
    /// Gets user by username from Keycloak
    /// </summary>
    Task<KeycloakUser?> GetUserByUsernameAsync(string username);

    /// <summary>
    /// Gets user by email from Keycloak
    /// </summary>
    Task<KeycloakUser?> GetUserByEmailAsync(string email);

    /// <summary>
    /// Assigns role to user in Keycloak
    /// </summary>
    Task<bool> AssignRoleToUserAsync(string keycloakUserId, string roleName);

    /// <summary>
    /// Removes role from user in Keycloak
    /// </summary>
    Task<bool> RemoveRoleFromUserAsync(string keycloakUserId, string roleName);

    /// <summary>
    /// Gets user roles from Keycloak
    /// </summary>
    Task<IEnumerable<KeycloakRole>> GetUserRolesAsync(string keycloakUserId);

    /// <summary>
    /// Creates a role in Keycloak
    /// </summary>
    Task<bool> CreateRoleAsync(string roleName, string? description = null);

    /// <summary>
    /// Updates a role in Keycloak
    /// </summary>
    Task<bool> UpdateRoleAsync(string roleName, string? newName = null, string? description = null);

    /// <summary>
    /// Deletes a role from Keycloak
    /// </summary>
    Task<bool> DeleteRoleAsync(string roleName);

    /// <summary>
    /// Gets all roles from Keycloak
    /// </summary>
    Task<IEnumerable<KeycloakRole>> GetRolesAsync();

    /// <summary>
    /// Initiates password reset in Keycloak
    /// </summary>
    Task<bool> InitiatePasswordResetAsync(string keycloakUserId);

    /// <summary>
    /// Sets user password in Keycloak
    /// </summary>
    Task<bool> SetUserPasswordAsync(string keycloakUserId, string password, bool temporary = false);

    /// <summary>
    /// Enables/disables user account in Keycloak
    /// </summary>
    Task<bool> SetUserEnabledAsync(string keycloakUserId, bool enabled);

    /// <summary>
    /// Gets admin access token for Keycloak API operations
    /// </summary>
    Task<string?> GetAdminTokenAsync();
}