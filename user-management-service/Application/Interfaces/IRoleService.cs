using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for role management operations
/// </summary>
public interface IRoleService
{
    /// <summary>
    /// Gets all roles with pagination
    /// </summary>
    Task<PagedResult<RoleDto>> GetRolesAsync(int page = 1, int pageSize = 10, string? searchTerm = null);

    /// <summary>
    /// Gets a role by ID
    /// </summary>
    Task<RoleDto?> GetRoleByIdAsync(Guid id);

    /// <summary>
    /// Gets a role by name
    /// </summary>
    Task<RoleDto?> GetRoleByNameAsync(string name);

    /// <summary>
    /// Creates a new role
    /// </summary>
    Task<RoleDto> CreateRoleAsync(CreateRoleRequest request);

    /// <summary>
    /// Updates an existing role
    /// </summary>
    Task<RoleDto> UpdateRoleAsync(Guid id, UpdateRoleRequest request);

    /// <summary>
    /// Deletes a role
    /// </summary>
    Task<bool> DeleteRoleAsync(Guid id);

    /// <summary>
    /// Assigns a permission to a role
    /// </summary>
    Task<bool> AssignPermissionAsync(Guid roleId, Guid permissionId);

    /// <summary>
    /// Removes a permission from a role
    /// </summary>
    Task<bool> RemovePermissionAsync(Guid roleId, Guid permissionId);

    /// <summary>
    /// Gets all permissions assigned to a role
    /// </summary>
    Task<IEnumerable<PermissionDto>> GetRolePermissionsAsync(Guid roleId);

    /// <summary>
    /// Gets all users assigned to a role
    /// </summary>
    Task<IEnumerable<UserDto>> GetRoleUsersAsync(Guid roleId);

    /// <summary>
    /// Synchronizes roles with Keycloak
    /// </summary>
    Task SynchronizeRolesWithKeycloakAsync();
}