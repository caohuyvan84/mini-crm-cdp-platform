using UserManagementService.Domain.Entities;
using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for user management operations
/// </summary>
public interface IUserService
{
    /// <summary>
    /// Gets all users with pagination
    /// </summary>
    Task<PagedResult<UserDto>> GetUsersAsync(int page = 1, int pageSize = 10, string? searchTerm = null);

    /// <summary>
    /// Gets a user by ID
    /// </summary>
    Task<UserDto?> GetUserByIdAsync(Guid id);

    /// <summary>
    /// Gets a user by username
    /// </summary>
    Task<UserDto?> GetUserByUsernameAsync(string username);

    /// <summary>
    /// Gets a user by email
    /// </summary>
    Task<UserDto?> GetUserByEmailAsync(string email);

    /// <summary>
    /// Creates a new user
    /// </summary>
    Task<UserDto> CreateUserAsync(CreateUserRequest request);

    /// <summary>
    /// Updates an existing user
    /// </summary>
    Task<UserDto> UpdateUserAsync(Guid id, UpdateUserRequest request);

    /// <summary>
    /// Activates a user account
    /// </summary>
    Task<bool> ActivateUserAsync(Guid id);

    /// <summary>
    /// Deactivates a user account
    /// </summary>
    Task<bool> DeactivateUserAsync(Guid id);

    /// <summary>
    /// Deletes a user (soft delete)
    /// </summary>
    Task<bool> DeleteUserAsync(Guid id);

    /// <summary>
    /// Assigns a role to a user
    /// </summary>
    Task<bool> AssignRoleAsync(Guid userId, Guid roleId);

    /// <summary>
    /// Removes a role from a user
    /// </summary>
    Task<bool> RemoveRoleAsync(Guid userId, Guid roleId);

    /// <summary>
    /// Gets all roles assigned to a user
    /// </summary>
    Task<IEnumerable<RoleDto>> GetUserRolesAsync(Guid userId);

    /// <summary>
    /// Synchronizes user data with Keycloak
    /// </summary>
    Task<UserDto> SynchronizeWithKeycloakAsync(Guid userId);

    /// <summary>
    /// Updates user's last login timestamp
    /// </summary>
    Task UpdateLastLoginAsync(Guid userId);
}