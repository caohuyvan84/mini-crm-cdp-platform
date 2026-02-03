using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for permission management operations
/// </summary>
public interface IPermissionService
{
    /// <summary>
    /// Gets all permissions with pagination
    /// </summary>
    Task<PagedResult<PermissionDto>> GetPermissionsAsync(int page = 1, int pageSize = 10, string? searchTerm = null);

    /// <summary>
    /// Gets a permission by ID
    /// </summary>
    Task<PermissionDto?> GetPermissionByIdAsync(Guid id);

    /// <summary>
    /// Gets permissions by resource
    /// </summary>
    Task<IEnumerable<PermissionDto>> GetPermissionsByResourceAsync(string resource);

    /// <summary>
    /// Creates a new permission
    /// </summary>
    Task<PermissionDto> CreatePermissionAsync(CreatePermissionRequest request);

    /// <summary>
    /// Updates an existing permission
    /// </summary>
    Task<PermissionDto> UpdatePermissionAsync(Guid id, UpdatePermissionRequest request);

    /// <summary>
    /// Deletes a permission
    /// </summary>
    Task<bool> DeletePermissionAsync(Guid id);

    /// <summary>
    /// Gets all available resources
    /// </summary>
    Task<IEnumerable<string>> GetResourcesAsync();

    /// <summary>
    /// Gets all available actions for a resource
    /// </summary>
    Task<IEnumerable<string>> GetActionsForResourceAsync(string resource);
}