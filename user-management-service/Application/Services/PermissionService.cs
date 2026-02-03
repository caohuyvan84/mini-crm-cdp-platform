using Microsoft.EntityFrameworkCore;
using AutoMapper;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Domain.Entities;
using UserManagementService.Infrastructure.Data;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for permission management operations
/// </summary>
public class PermissionService : IPermissionService
{
    private readonly UserManagementDbContext _context;
    private readonly IAuditService _auditService;
    private readonly IMapper _mapper;
    private readonly ILogger<PermissionService> _logger;

    public PermissionService(
        UserManagementDbContext context,
        IAuditService auditService,
        IMapper mapper,
        ILogger<PermissionService> logger)
    {
        _context = context;
        _auditService = auditService;
        _mapper = mapper;
        _logger = logger;
    }

    public async Task<PagedResult<PermissionDto>> GetPermissionsAsync(int page = 1, int pageSize = 10, string? searchTerm = null)
    {
        try
        {
            var query = _context.Permissions.AsQueryable();

            if (!string.IsNullOrEmpty(searchTerm))
            {
                query = query.Where(p => 
                    p.Resource.Contains(searchTerm) ||
                    p.Action.Contains(searchTerm) ||
                    (p.Description != null && p.Description.Contains(searchTerm)));
            }

            var totalCount = await query.CountAsync();
            var permissions = await query
                .OrderBy(p => p.Resource)
                .ThenBy(p => p.Action)
                .Skip((page - 1) * pageSize)
                .Take(pageSize)
                .ToListAsync();

            var permissionDtos = _mapper.Map<List<PermissionDto>>(permissions);

            _logger.LogDebug("Retrieved {Count} permissions (page {Page}, size {PageSize})", permissions.Count, page, pageSize);

            return new PagedResult<PermissionDto>
            {
                Items = permissionDtos,
                TotalCount = totalCount,
                Page = page,
                PageSize = pageSize
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions");
            throw;
        }
    }

    public async Task<PermissionDto?> GetPermissionByIdAsync(Guid id)
    {
        try
        {
            var permission = await _context.Permissions.FindAsync(id);

            if (permission == null)
            {
                _logger.LogWarning("Permission with ID {PermissionId} not found", id);
                return null;
            }

            return _mapper.Map<PermissionDto>(permission);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permission by ID {PermissionId}", id);
            throw;
        }
    }

    public async Task<IEnumerable<PermissionDto>> GetPermissionsByResourceAsync(string resource)
    {
        try
        {
            var permissions = await _context.Permissions
                .Where(p => p.Resource == resource)
                .OrderBy(p => p.Action)
                .ToListAsync();

            return _mapper.Map<List<PermissionDto>>(permissions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions for resource {Resource}", resource);
            throw;
        }
    }

    public async Task<PermissionDto> CreatePermissionAsync(CreatePermissionRequest request)
    {
        try
        {
            _logger.LogInformation("Creating permission {Resource}:{Action}", request.Resource, request.Action);

            // Check if permission already exists
            var existingPermission = await _context.Permissions
                .FirstOrDefaultAsync(p => p.Resource == request.Resource && p.Action == request.Action);

            if (existingPermission != null)
            {
                throw new InvalidOperationException($"Permission '{request.Resource}:{request.Action}' already exists");
            }

            // Create permission
            var permission = new Permission
            {
                Id = Guid.NewGuid(),
                Resource = request.Resource,
                Action = request.Action,
                Description = request.Description,
                CreatedAt = DateTime.UtcNow
            };

            _context.Permissions.Add(permission);
            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Create",
                ResourceType = "Permission",
                ResourceId = permission.Id.ToString(),
                NewValues = new { permission.Resource, permission.Action, permission.Description }
            });

            _logger.LogInformation("Permission {Resource}:{Action} created successfully with ID {PermissionId}", 
                request.Resource, request.Action, permission.Id);

            return _mapper.Map<PermissionDto>(permission);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating permission {Resource}:{Action}", request.Resource, request.Action);
            throw;
        }
    }

    public async Task<PermissionDto> UpdatePermissionAsync(Guid id, UpdatePermissionRequest request)
    {
        try
        {
            _logger.LogInformation("Updating permission {PermissionId}", id);

            var permission = await _context.Permissions.FindAsync(id);
            if (permission == null)
            {
                throw new InvalidOperationException($"Permission with ID {id} not found");
            }

            var oldValues = new
            {
                permission.Resource,
                permission.Action,
                permission.Description
            };

            // Update permission properties
            if (!string.IsNullOrEmpty(request.Resource))
            {
                // Check if new resource:action combination already exists
                if (request.Resource != permission.Resource || 
                    (!string.IsNullOrEmpty(request.Action) && request.Action != permission.Action))
                {
                    var newAction = request.Action ?? permission.Action;
                    var existingPermission = await _context.Permissions
                        .FirstOrDefaultAsync(p => p.Resource == request.Resource && p.Action == newAction && p.Id != id);

                    if (existingPermission != null)
                    {
                        throw new InvalidOperationException($"Permission '{request.Resource}:{newAction}' already exists");
                    }
                }

                permission.Resource = request.Resource;
            }

            if (!string.IsNullOrEmpty(request.Action))
                permission.Action = request.Action;
            if (request.Description != null)
                permission.Description = request.Description;

            await _context.SaveChangesAsync();

            var newValues = new
            {
                permission.Resource,
                permission.Action,
                permission.Description
            };

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Update",
                ResourceType = "Permission",
                ResourceId = permission.Id.ToString(),
                OldValues = oldValues,
                NewValues = newValues
            });

            _logger.LogInformation("Permission {PermissionId} updated successfully", id);

            return _mapper.Map<PermissionDto>(permission);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating permission {PermissionId}", id);
            throw;
        }
    }

    public async Task<bool> DeletePermissionAsync(Guid id)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Deleting permission {PermissionId}", id);

            var permission = await _context.Permissions
                .Include(p => p.RolePermissions)
                .FirstOrDefaultAsync(p => p.Id == id);

            if (permission == null)
            {
                _logger.LogWarning("Permission with ID {PermissionId} not found for deletion", id);
                return false;
            }

            // Check if permission is assigned to any roles
            if (permission.RolePermissions.Any())
            {
                throw new InvalidOperationException($"Cannot delete permission '{permission.FullName}' because it is assigned to {permission.RolePermissions.Count} role(s)");
            }

            var oldValues = new
            {
                permission.Resource,
                permission.Action,
                permission.Description
            };

            // Remove permission
            _context.Permissions.Remove(permission);
            await _context.SaveChangesAsync();
            await transaction.CommitAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = Guid.Empty, // System action
                Action = "Delete",
                ResourceType = "Permission",
                ResourceId = permission.Id.ToString(),
                OldValues = oldValues
            });

            _logger.LogInformation("Permission {PermissionId} deleted successfully", id);
            return true;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error deleting permission {PermissionId}", id);
            throw;
        }
    }

    public async Task<IEnumerable<string>> GetResourcesAsync()
    {
        try
        {
            var resources = await _context.Permissions
                .Select(p => p.Resource)
                .Distinct()
                .OrderBy(r => r)
                .ToListAsync();

            _logger.LogDebug("Retrieved {Count} unique resources", resources.Count);
            return resources;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving resources");
            throw;
        }
    }

    public async Task<IEnumerable<string>> GetActionsForResourceAsync(string resource)
    {
        try
        {
            var actions = await _context.Permissions
                .Where(p => p.Resource == resource)
                .Select(p => p.Action)
                .Distinct()
                .OrderBy(a => a)
                .ToListAsync();

            _logger.LogDebug("Retrieved {Count} actions for resource {Resource}", actions.Count, resource);
            return actions;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving actions for resource {Resource}", resource);
            throw;
        }
    }
}