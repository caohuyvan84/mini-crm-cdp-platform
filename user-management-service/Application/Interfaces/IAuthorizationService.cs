using System.Security.Claims;
using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for authorization operations
/// </summary>
public interface IAuthorizationService
{
    /// <summary>
    /// Checks if a user has permission to perform an action on a resource
    /// </summary>
    Task<bool> AuthorizeAsync(ClaimsPrincipal user, string resource, string action);

    /// <summary>
    /// Checks if a user has permission by user ID
    /// </summary>
    Task<bool> HasPermissionAsync(Guid userId, string resource, string action);

    /// <summary>
    /// Gets all permissions for a user
    /// </summary>
    Task<IEnumerable<PermissionDto>> GetUserPermissionsAsync(Guid userId);

    /// <summary>
    /// Gets effective permissions for a user (including role-based permissions)
    /// </summary>
    Task<IEnumerable<PermissionDto>> GetEffectivePermissionsAsync(Guid userId);

    /// <summary>
    /// Checks if a user has any of the specified roles
    /// </summary>
    Task<bool> HasAnyRoleAsync(Guid userId, params string[] roleNames);

    /// <summary>
    /// Checks if a user has all of the specified roles
    /// </summary>
    Task<bool> HasAllRolesAsync(Guid userId, params string[] roleNames);

    /// <summary>
    /// Gets user ID from claims principal
    /// </summary>
    Guid? GetUserIdFromClaims(ClaimsPrincipal user);

    /// <summary>
    /// Gets username from claims principal
    /// </summary>
    string? GetUsernameFromClaims(ClaimsPrincipal user);

    /// <summary>
    /// Synchronizes roles with Keycloak
    /// </summary>
    Task SynchronizeRolesWithKeycloakAsync();
}