using Microsoft.EntityFrameworkCore;
using System.Security.Claims;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Infrastructure.Data;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for authorization operations and RBAC enforcement
/// </summary>
public class AuthorizationService : IAuthorizationService
{
    private readonly UserManagementDbContext _context;
    private readonly IKeycloakService _keycloakService;
    private readonly ILogger<AuthorizationService> _logger;

    public AuthorizationService(
        UserManagementDbContext context,
        IKeycloakService keycloakService,
        ILogger<AuthorizationService> logger)
    {
        _context = context;
        _keycloakService = keycloakService;
        _logger = logger;
    }

    public async Task<bool> AuthorizeAsync(ClaimsPrincipal user, string resource, string action)
    {
        try
        {
            var userId = GetUserIdFromClaims(user);
            if (!userId.HasValue)
            {
                _logger.LogWarning("Authorization failed: Invalid user claims");
                return false;
            }

            return await HasPermissionAsync(userId.Value, resource, action);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during authorization for resource {Resource} and action {Action}", resource, action);
            return false;
        }
    }

    public async Task<bool> HasPermissionAsync(Guid userId, string resource, string action)
    {
        try
        {
            _logger.LogDebug("Checking permission for user {UserId}: {Resource}:{Action}", userId, resource, action);

            // Get user with roles and permissions
            var userPermissions = await _context.Users
                .Where(u => u.Id == userId && u.IsActive)
                .SelectMany(u => u.UserRoles)
                .Where(ur => ur.Role.IsActive)
                .SelectMany(ur => ur.Role.RolePermissions)
                .Select(rp => rp.Permission)
                .Where(p => p.Resource == resource && p.Action == action)
                .AnyAsync();

            _logger.LogDebug("Permission check result for user {UserId}: {Resource}:{Action} = {HasPermission}", 
                userId, resource, action, userPermissions);

            return userPermissions;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error checking permission for user {UserId}: {Resource}:{Action}", userId, resource, action);
            return false;
        }
    }

    public async Task<IEnumerable<PermissionDto>> GetUserPermissionsAsync(Guid userId)
    {
        try
        {
            var permissions = await _context.Users
                .Where(u => u.Id == userId && u.IsActive)
                .SelectMany(u => u.UserRoles)
                .Where(ur => ur.Role.IsActive)
                .SelectMany(ur => ur.Role.RolePermissions)
                .Select(rp => rp.Permission)
                .Distinct()
                .ToListAsync();

            var permissionDtos = permissions.Select(p => new PermissionDto
            {
                Id = p.Id,
                Resource = p.Resource,
                Action = p.Action,
                FullName = p.FullName,
                Description = p.Description,
                CreatedAt = p.CreatedAt
            });

            _logger.LogDebug("Retrieved {Count} permissions for user {UserId}", permissions.Count, userId);
            return permissionDtos;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions for user {UserId}", userId);
            throw;
        }
    }

    public async Task<IEnumerable<PermissionDto>> GetEffectivePermissionsAsync(Guid userId)
    {
        try
        {
            // For now, effective permissions are the same as user permissions
            // In the future, this could include inherited permissions, temporary permissions, etc.
            return await GetUserPermissionsAsync(userId);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving effective permissions for user {UserId}", userId);
            throw;
        }
    }

    public async Task<bool> HasAnyRoleAsync(Guid userId, params string[] roleNames)
    {
        try
        {
            if (!roleNames.Any())
                return false;

            var hasRole = await _context.Users
                .Where(u => u.Id == userId && u.IsActive)
                .SelectMany(u => u.UserRoles)
                .Where(ur => ur.Role.IsActive)
                .Select(ur => ur.Role.Name)
                .AnyAsync(roleName => roleNames.Contains(roleName));

            _logger.LogDebug("User {UserId} has any of roles [{Roles}]: {HasRole}", 
                userId, string.Join(", ", roleNames), hasRole);

            return hasRole;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error checking if user {UserId} has any of roles [{Roles}]", 
                userId, string.Join(", ", roleNames));
            return false;
        }
    }

    public async Task<bool> HasAllRolesAsync(Guid userId, params string[] roleNames)
    {
        try
        {
            if (!roleNames.Any())
                return true;

            var userRoles = await _context.Users
                .Where(u => u.Id == userId && u.IsActive)
                .SelectMany(u => u.UserRoles)
                .Where(ur => ur.Role.IsActive)
                .Select(ur => ur.Role.Name)
                .ToListAsync();

            var hasAllRoles = roleNames.All(roleName => userRoles.Contains(roleName));

            _logger.LogDebug("User {UserId} has all roles [{Roles}]: {HasAllRoles}", 
                userId, string.Join(", ", roleNames), hasAllRoles);

            return hasAllRoles;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error checking if user {UserId} has all roles [{Roles}]", 
                userId, string.Join(", ", roleNames));
            return false;
        }
    }

    public Guid? GetUserIdFromClaims(ClaimsPrincipal user)
    {
        try
        {
            var userIdClaim = user.FindFirst(ClaimTypes.NameIdentifier);
            if (userIdClaim != null && Guid.TryParse(userIdClaim.Value, out var userId))
            {
                return userId;
            }

            _logger.LogWarning("Invalid or missing user ID claim");
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error extracting user ID from claims");
            return null;
        }
    }

    public string? GetUsernameFromClaims(ClaimsPrincipal user)
    {
        try
        {
            var usernameClaim = user.FindFirst(ClaimTypes.Name);
            return usernameClaim?.Value;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error extracting username from claims");
            return null;
        }
    }

    public async Task SynchronizeRolesWithKeycloakAsync()
    {
        try
        {
            _logger.LogInformation("Synchronizing roles with Keycloak for authorization");

            // Get all users with Keycloak IDs
            var users = await _context.Users
                .Where(u => !string.IsNullOrEmpty(u.KeycloakId))
                .Include(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .ToListAsync();

            var syncCount = 0;

            foreach (var user in users)
            {
                try
                {
                    // Get user roles from Keycloak
                    var keycloakRoles = await _keycloakService.GetUserRolesAsync(user.KeycloakId!);
                    var keycloakRoleNames = keycloakRoles.Select(r => r.Name).ToHashSet();

                    // Get current local roles
                    var localRoleNames = user.UserRoles.Select(ur => ur.Role.Name).ToHashSet();

                    // Find roles to add (in Keycloak but not local)
                    var rolesToAdd = keycloakRoleNames.Except(localRoleNames).ToList();

                    // Find roles to remove (in local but not Keycloak)
                    var rolesToRemove = localRoleNames.Except(keycloakRoleNames).ToList();

                    // Add missing roles
                    foreach (var roleName in rolesToAdd)
                    {
                        var role = await _context.Roles.FirstOrDefaultAsync(r => r.Name == roleName);
                        if (role != null)
                        {
                            var userRole = new Domain.Entities.UserRole
                            {
                                UserId = user.Id,
                                RoleId = role.Id,
                                AssignedAt = DateTime.UtcNow
                            };
                            _context.UserRoles.Add(userRole);
                            syncCount++;
                            
                            _logger.LogDebug("Added role {RoleName} to user {UserId} from Keycloak sync", roleName, user.Id);
                        }
                    }

                    // Remove extra roles
                    foreach (var roleName in rolesToRemove)
                    {
                        var userRole = user.UserRoles.FirstOrDefault(ur => ur.Role.Name == roleName);
                        if (userRole != null)
                        {
                            _context.UserRoles.Remove(userRole);
                            syncCount++;
                            
                            _logger.LogDebug("Removed role {RoleName} from user {UserId} from Keycloak sync", roleName, user.Id);
                        }
                    }
                }
                catch (Exception ex)
                {
                    _logger.LogWarning(ex, "Failed to synchronize roles for user {UserId} with Keycloak ID {KeycloakId}", 
                        user.Id, user.KeycloakId);
                }
            }

            if (syncCount > 0)
            {
                await _context.SaveChangesAsync();
            }

            _logger.LogInformation("Role synchronization completed. {SyncCount} role assignments synchronized for {UserCount} users", 
                syncCount, users.Count);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing roles with Keycloak for authorization");
            throw;
        }
    }
}