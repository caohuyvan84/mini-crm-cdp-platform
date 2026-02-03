using Microsoft.EntityFrameworkCore;
using AutoMapper;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Domain.Entities;
using UserManagementService.Infrastructure.Data;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for role management operations with Keycloak synchronization
/// </summary>
public class RoleService : IRoleService
{
    private readonly UserManagementDbContext _context;
    private readonly IKeycloakService _keycloakService;
    private readonly IAuditService _auditService;
    private readonly IMapper _mapper;
    private readonly ILogger<RoleService> _logger;

    public RoleService(
        UserManagementDbContext context,
        IKeycloakService keycloakService,
        IAuditService auditService,
        IMapper mapper,
        ILogger<RoleService> logger)
    {
        _context = context;
        _keycloakService = keycloakService;
        _auditService = auditService;
        _mapper = mapper;
        _logger = logger;
    }

    public async Task<PagedResult<RoleDto>> GetRolesAsync(int page = 1, int pageSize = 10, string? searchTerm = null)
    {
        try
        {
            var query = _context.Roles
                .Include(r => r.RolePermissions)
                .ThenInclude(rp => rp.Permission)
                .Include(r => r.UserRoles)
                .AsQueryable();

            if (!string.IsNullOrEmpty(searchTerm))
            {
                query = query.Where(r => 
                    r.Name.Contains(searchTerm) ||
                    (r.DisplayName != null && r.DisplayName.Contains(searchTerm)) ||
                    (r.Description != null && r.Description.Contains(searchTerm)));
            }

            var totalCount = await query.CountAsync();
            var roles = await query
                .OrderBy(r => r.Name)
                .Skip((page - 1) * pageSize)
                .Take(pageSize)
                .ToListAsync();

            var roleDtos = _mapper.Map<List<RoleDto>>(roles);

            _logger.LogDebug("Retrieved {Count} roles (page {Page}, size {PageSize})", roles.Count, page, pageSize);

            return new PagedResult<RoleDto>
            {
                Items = roleDtos,
                TotalCount = totalCount,
                Page = page,
                PageSize = pageSize
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving roles");
            throw;
        }
    }

    public async Task<RoleDto?> GetRoleByIdAsync(Guid id)
    {
        try
        {
            var role = await _context.Roles
                .Include(r => r.RolePermissions)
                .ThenInclude(rp => rp.Permission)
                .Include(r => r.UserRoles)
                .FirstOrDefaultAsync(r => r.Id == id);

            if (role == null)
            {
                _logger.LogWarning("Role with ID {RoleId} not found", id);
                return null;
            }

            return _mapper.Map<RoleDto>(role);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving role by ID {RoleId}", id);
            throw;
        }
    }

    public async Task<RoleDto?> GetRoleByNameAsync(string name)
    {
        try
        {
            var role = await _context.Roles
                .Include(r => r.RolePermissions)
                .ThenInclude(rp => rp.Permission)
                .Include(r => r.UserRoles)
                .FirstOrDefaultAsync(r => r.Name == name);

            if (role == null)
            {
                _logger.LogDebug("Role with name {RoleName} not found", name);
                return null;
            }

            return _mapper.Map<RoleDto>(role);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving role by name {RoleName}", name);
            throw;
        }
    }

    public async Task<RoleDto> CreateRoleAsync(CreateRoleRequest request)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Creating role {RoleName}", request.Name);

            // Check if role already exists
            var existingRole = await _context.Roles
                .FirstOrDefaultAsync(r => r.Name == request.Name);

            if (existingRole != null)
            {
                throw new InvalidOperationException($"Role with name '{request.Name}' already exists");
            }

            // Create role in Keycloak first
            var keycloakSuccess = await _keycloakService.CreateRoleAsync(request.Name, request.Description);
            if (!keycloakSuccess)
            {
                throw new InvalidOperationException("Failed to create role in Keycloak");
            }

            // Create role in local database
            var role = new Role
            {
                Id = Guid.NewGuid(),
                Name = request.Name,
                DisplayName = request.DisplayName,
                Description = request.Description,
                IsActive = request.IsActive,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };

            _context.Roles.Add(role);
            await _context.SaveChangesAsync();

            // Assign permissions if specified
            if (request.PermissionIds.Any())
            {
                foreach (var permissionId in request.PermissionIds)
                {
                    var permission = await _context.Permissions.FindAsync(permissionId);
                    if (permission != null)
                    {
                        var rolePermission = new RolePermission
                        {
                            RoleId = role.Id,
                            PermissionId = permissionId,
                            GrantedAt = DateTime.UtcNow
                        };
                        _context.RolePermissions.Add(rolePermission);
                    }
                }
                await _context.SaveChangesAsync();
            }

            await transaction.CommitAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Create",
                ResourceType = "Role",
                ResourceId = role.Id.ToString(),
                NewValues = new { role.Name, role.DisplayName, role.Description, role.IsActive }
            });

            _logger.LogInformation("Role {RoleName} created successfully with ID {RoleId}", request.Name, role.Id);

            // Return role with permissions
            var createdRole = await GetRoleByIdAsync(role.Id);
            return createdRole!;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error creating role {RoleName}", request.Name);
            throw;
        }
    }

    public async Task<RoleDto> UpdateRoleAsync(Guid id, UpdateRoleRequest request)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Updating role {RoleId}", id);

            var role = await _context.Roles
                .Include(r => r.RolePermissions)
                .FirstOrDefaultAsync(r => r.Id == id);

            if (role == null)
            {
                throw new InvalidOperationException($"Role with ID {id} not found");
            }

            var oldValues = new
            {
                role.Name,
                role.DisplayName,
                role.Description,
                role.IsActive,
                Permissions = role.RolePermissions.Select(rp => rp.PermissionId).ToList()
            };

            var oldName = role.Name;

            // Update role properties
            if (!string.IsNullOrEmpty(request.Name))
                role.Name = request.Name;
            if (request.DisplayName != null)
                role.DisplayName = request.DisplayName;
            if (request.Description != null)
                role.Description = request.Description;
            if (request.IsActive.HasValue)
                role.IsActive = request.IsActive.Value;

            role.UpdatedAt = DateTime.UtcNow;

            // Update role in Keycloak if name changed
            if (!string.IsNullOrEmpty(request.Name) && request.Name != oldName)
            {
                await _keycloakService.UpdateRoleAsync(oldName, request.Name, request.Description);
            }
            else if (request.Description != null)
            {
                await _keycloakService.UpdateRoleAsync(role.Name, null, request.Description);
            }

            // Update permissions if specified
            if (request.PermissionIds != null)
            {
                // Remove existing permissions
                var existingRolePermissions = await _context.RolePermissions
                    .Where(rp => rp.RoleId == id)
                    .ToListAsync();

                _context.RolePermissions.RemoveRange(existingRolePermissions);

                // Add new permissions
                foreach (var permissionId in request.PermissionIds)
                {
                    var permission = await _context.Permissions.FindAsync(permissionId);
                    if (permission != null)
                    {
                        var rolePermission = new RolePermission
                        {
                            RoleId = id,
                            PermissionId = permissionId,
                            GrantedAt = DateTime.UtcNow
                        };
                        _context.RolePermissions.Add(rolePermission);
                    }
                }
            }

            await _context.SaveChangesAsync();
            await transaction.CommitAsync();

            var newValues = new
            {
                role.Name,
                role.DisplayName,
                role.Description,
                role.IsActive,
                Permissions = request.PermissionIds ?? oldValues.Permissions
            };

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Update",
                ResourceType = "Role",
                ResourceId = role.Id.ToString(),
                OldValues = oldValues,
                NewValues = newValues
            });

            _logger.LogInformation("Role {RoleId} updated successfully", id);

            // Return updated role with permissions
            var updatedRole = await GetRoleByIdAsync(id);
            return updatedRole!;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error updating role {RoleId}", id);
            throw;
        }
    }

    public async Task<bool> DeleteRoleAsync(Guid id)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Deleting role {RoleId}", id);

            var role = await _context.Roles
                .Include(r => r.UserRoles)
                .Include(r => r.RolePermissions)
                .FirstOrDefaultAsync(r => r.Id == id);

            if (role == null)
            {
                _logger.LogWarning("Role with ID {RoleId} not found for deletion", id);
                return false;
            }

            // Check if role is assigned to any users
            if (role.UserRoles.Any())
            {
                throw new InvalidOperationException($"Cannot delete role '{role.Name}' because it is assigned to {role.UserRoles.Count} user(s)");
            }

            var oldValues = new
            {
                role.Name,
                role.DisplayName,
                role.Description,
                role.IsActive
            };

            // Delete from Keycloak first
            await _keycloakService.DeleteRoleAsync(role.Name);

            // Remove role permissions
            _context.RolePermissions.RemoveRange(role.RolePermissions);

            // Remove role
            _context.Roles.Remove(role);

            await _context.SaveChangesAsync();
            await transaction.CommitAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Delete",
                ResourceType = "Role",
                ResourceId = role.Id.ToString(),
                OldValues = oldValues
            });

            _logger.LogInformation("Role {RoleId} deleted successfully", id);
            return true;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error deleting role {RoleId}", id);
            throw;
        }
    }

    public async Task<bool> AssignPermissionAsync(Guid roleId, Guid permissionId)
    {
        try
        {
            _logger.LogInformation("Assigning permission {PermissionId} to role {RoleId}", permissionId, roleId);

            var role = await _context.Roles.FindAsync(roleId);
            var permission = await _context.Permissions.FindAsync(permissionId);

            if (role == null || permission == null)
            {
                _logger.LogWarning("Role {RoleId} or permission {PermissionId} not found", roleId, permissionId);
                return false;
            }

            // Check if permission is already assigned
            var existingRolePermission = await _context.RolePermissions
                .FirstOrDefaultAsync(rp => rp.RoleId == roleId && rp.PermissionId == permissionId);

            if (existingRolePermission != null)
            {
                _logger.LogInformation("Permission {PermissionId} already assigned to role {RoleId}", permissionId, roleId);
                return true;
            }

            // Assign permission
            var rolePermission = new RolePermission
            {
                RoleId = roleId,
                PermissionId = permissionId,
                GrantedAt = DateTime.UtcNow
            };

            _context.RolePermissions.Add(rolePermission);
            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Assign Permission",
                ResourceType = "RolePermission",
                ResourceId = $"{roleId}:{permissionId}",
                NewValues = new { RoleName = role.Name, PermissionName = permission.FullName }
            });

            _logger.LogInformation("Permission {PermissionId} assigned to role {RoleId} successfully", permissionId, roleId);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error assigning permission {PermissionId} to role {RoleId}", permissionId, roleId);
            throw;
        }
    }

    public async Task<bool> RemovePermissionAsync(Guid roleId, Guid permissionId)
    {
        try
        {
            _logger.LogInformation("Removing permission {PermissionId} from role {RoleId}", permissionId, roleId);

            var role = await _context.Roles.FindAsync(roleId);
            var permission = await _context.Permissions.FindAsync(permissionId);

            if (role == null || permission == null)
            {
                _logger.LogWarning("Role {RoleId} or permission {PermissionId} not found", roleId, permissionId);
                return false;
            }

            var rolePermission = await _context.RolePermissions
                .FirstOrDefaultAsync(rp => rp.RoleId == roleId && rp.PermissionId == permissionId);

            if (rolePermission == null)
            {
                _logger.LogInformation("Permission {PermissionId} not assigned to role {RoleId}", permissionId, roleId);
                return true;
            }

            // Remove permission
            _context.RolePermissions.Remove(rolePermission);
            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Remove Permission",
                ResourceType = "RolePermission",
                ResourceId = $"{roleId}:{permissionId}",
                OldValues = new { RoleName = role.Name, PermissionName = permission.FullName }
            });

            _logger.LogInformation("Permission {PermissionId} removed from role {RoleId} successfully", permissionId, roleId);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error removing permission {PermissionId} from role {RoleId}", permissionId, roleId);
            throw;
        }
    }

    public async Task<IEnumerable<PermissionDto>> GetRolePermissionsAsync(Guid roleId)
    {
        try
        {
            var permissions = await _context.RolePermissions
                .Where(rp => rp.RoleId == roleId)
                .Include(rp => rp.Permission)
                .Select(rp => rp.Permission)
                .ToListAsync();

            return _mapper.Map<List<PermissionDto>>(permissions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions for role {RoleId}", roleId);
            throw;
        }
    }

    public async Task<IEnumerable<UserDto>> GetRoleUsersAsync(Guid roleId)
    {
        try
        {
            var users = await _context.UserRoles
                .Where(ur => ur.RoleId == roleId)
                .Include(ur => ur.User)
                .ThenInclude(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .Select(ur => ur.User)
                .ToListAsync();

            return _mapper.Map<List<UserDto>>(users);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving users for role {RoleId}", roleId);
            throw;
        }
    }

    public async Task SynchronizeRolesWithKeycloakAsync()
    {
        try
        {
            _logger.LogInformation("Synchronizing roles with Keycloak");

            // Get roles from Keycloak
            var keycloakRoles = await _keycloakService.GetRolesAsync();
            var localRoles = await _context.Roles.ToListAsync();

            var syncCount = 0;

            foreach (var keycloakRole in keycloakRoles)
            {
                var localRole = localRoles.FirstOrDefault(r => r.Name == keycloakRole.Name);
                
                if (localRole == null)
                {
                    // Create new local role
                    var newRole = new Role
                    {
                        Id = Guid.NewGuid(),
                        Name = keycloakRole.Name,
                        DisplayName = keycloakRole.Name,
                        Description = keycloakRole.Description,
                        IsActive = true,
                        KeycloakRoleId = keycloakRole.Id,
                        CreatedAt = DateTime.UtcNow,
                        UpdatedAt = DateTime.UtcNow
                    };

                    _context.Roles.Add(newRole);
                    syncCount++;
                    
                    _logger.LogInformation("Created local role {RoleName} from Keycloak", keycloakRole.Name);
                }
                else if (localRole.KeycloakRoleId != keycloakRole.Id)
                {
                    // Update Keycloak ID
                    localRole.KeycloakRoleId = keycloakRole.Id;
                    localRole.UpdatedAt = DateTime.UtcNow;
                    syncCount++;
                    
                    _logger.LogInformation("Updated Keycloak ID for role {RoleName}", keycloakRole.Name);
                }
            }

            if (syncCount > 0)
            {
                await _context.SaveChangesAsync();
                
                // Log audit event
                await _auditService.LogEventAsync(new AuditLogRequest
                {
                    UserId = Guid.Empty, // System action
                    Action = "Synchronize Roles",
                    ResourceType = "Role",
                    Metadata = new Dictionary<string, object>
                    {
                        ["SynchronizedCount"] = syncCount,
                        ["TotalKeycloakRoles"] = keycloakRoles.Count(),
                        ["TotalLocalRoles"] = localRoles.Count
                    }
                });
            }

            _logger.LogInformation("Role synchronization completed. {SyncCount} roles synchronized", syncCount);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing roles with Keycloak");
            throw;
        }
    }
}