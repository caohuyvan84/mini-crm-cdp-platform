using Microsoft.EntityFrameworkCore;
using AutoMapper;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Domain.Entities;
using UserManagementService.Infrastructure.Data;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for user management operations with Keycloak synchronization
/// </summary>
public class UserService : IUserService
{
    private readonly UserManagementDbContext _context;
    private readonly IKeycloakService _keycloakService;
    private readonly IAuditService _auditService;
    private readonly IMapper _mapper;
    private readonly ILogger<UserService> _logger;

    public UserService(
        UserManagementDbContext context,
        IKeycloakService keycloakService,
        IAuditService auditService,
        IMapper mapper,
        ILogger<UserService> logger)
    {
        _context = context;
        _keycloakService = keycloakService;
        _auditService = auditService;
        _mapper = mapper;
        _logger = logger;
    }

    public async Task<PagedResult<UserDto>> GetUsersAsync(int page = 1, int pageSize = 10, string? searchTerm = null)
    {
        try
        {
            var query = _context.Users
                .Include(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .AsQueryable();

            if (!string.IsNullOrEmpty(searchTerm))
            {
                query = query.Where(u => 
                    u.Username.Contains(searchTerm) ||
                    u.Email.Contains(searchTerm) ||
                    (u.FirstName != null && u.FirstName.Contains(searchTerm)) ||
                    (u.LastName != null && u.LastName.Contains(searchTerm)));
            }

            var totalCount = await query.CountAsync();
            var users = await query
                .OrderBy(u => u.Username)
                .Skip((page - 1) * pageSize)
                .Take(pageSize)
                .ToListAsync();

            var userDtos = _mapper.Map<List<UserDto>>(users);

            _logger.LogDebug("Retrieved {Count} users (page {Page}, size {PageSize})", users.Count, page, pageSize);

            return new PagedResult<UserDto>
            {
                Items = userDtos,
                TotalCount = totalCount,
                Page = page,
                PageSize = pageSize
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving users");
            throw;
        }
    }

    public async Task<UserDto?> GetUserByIdAsync(Guid id)
    {
        try
        {
            var user = await _context.Users
                .Include(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .FirstOrDefaultAsync(u => u.Id == id);

            if (user == null)
            {
                _logger.LogWarning("User with ID {UserId} not found", id);
                return null;
            }

            return _mapper.Map<UserDto>(user);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving user by ID {UserId}", id);
            throw;
        }
    }

    public async Task<UserDto?> GetUserByUsernameAsync(string username)
    {
        try
        {
            var user = await _context.Users
                .Include(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .FirstOrDefaultAsync(u => u.Username == username);

            if (user == null)
            {
                _logger.LogDebug("User with username {Username} not found", username);
                return null;
            }

            return _mapper.Map<UserDto>(user);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving user by username {Username}", username);
            throw;
        }
    }

    public async Task<UserDto?> GetUserByEmailAsync(string email)
    {
        try
        {
            var user = await _context.Users
                .Include(u => u.UserRoles)
                .ThenInclude(ur => ur.Role)
                .FirstOrDefaultAsync(u => u.Email == email);

            if (user == null)
            {
                _logger.LogDebug("User with email {Email} not found", email);
                return null;
            }

            return _mapper.Map<UserDto>(user);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving user by email {Email}", email);
            throw;
        }
    }

    public async Task<UserDto> CreateUserAsync(CreateUserRequest request)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Creating user {Username}", request.Username);

            // Check if user already exists
            var existingUser = await _context.Users
                .FirstOrDefaultAsync(u => u.Username == request.Username || u.Email == request.Email);

            if (existingUser != null)
            {
                throw new InvalidOperationException($"User with username '{request.Username}' or email '{request.Email}' already exists");
            }

            // Create user in Keycloak first
            string? keycloakUserId = null;
            if (!string.IsNullOrEmpty(request.Password))
            {
                var keycloakRequest = new CreateKeycloakUserRequest
                {
                    Username = request.Username,
                    Email = request.Email,
                    FirstName = request.FirstName ?? string.Empty,
                    LastName = request.LastName ?? string.Empty,
                    Enabled = request.IsActive,
                    EmailVerified = false,
                    Credentials = new List<KeycloakCredential>
                    {
                        new KeycloakCredential
                        {
                            Type = "password",
                            Value = request.Password,
                            Temporary = false
                        }
                    }
                };

                keycloakUserId = await _keycloakService.CreateUserAsync(keycloakRequest);
                if (string.IsNullOrEmpty(keycloakUserId))
                {
                    throw new InvalidOperationException("Failed to create user in Keycloak");
                }
            }

            // Create user in local database
            var user = new User
            {
                Id = Guid.NewGuid(),
                Username = request.Username,
                Email = request.Email,
                FirstName = request.FirstName,
                LastName = request.LastName,
                IsActive = request.IsActive,
                KeycloakId = keycloakUserId,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };

            _context.Users.Add(user);
            await _context.SaveChangesAsync();

            // Assign roles if specified
            if (request.RoleIds.Any())
            {
                foreach (var roleId in request.RoleIds)
                {
                    var role = await _context.Roles.FindAsync(roleId);
                    if (role != null)
                    {
                        var userRole = new UserRole
                        {
                            UserId = user.Id,
                            RoleId = roleId,
                            AssignedAt = DateTime.UtcNow
                        };
                        _context.UserRoles.Add(userRole);

                        // Assign role in Keycloak if user was created there
                        if (!string.IsNullOrEmpty(keycloakUserId))
                        {
                            await _keycloakService.AssignRoleToUserAsync(keycloakUserId, role.Name);
                        }
                    }
                }
                await _context.SaveChangesAsync();
            }

            await transaction.CommitAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Create",
                ResourceType = "User",
                ResourceId = user.Id.ToString(),
                NewValues = new { user.Username, user.Email, user.IsActive }
            });

            _logger.LogInformation("User {Username} created successfully with ID {UserId}", request.Username, user.Id);

            // Return user with roles
            var createdUser = await GetUserByIdAsync(user.Id);
            return createdUser!;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error creating user {Username}", request.Username);
            throw;
        }
    }

    public async Task<UserDto> UpdateUserAsync(Guid id, UpdateUserRequest request)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Updating user {UserId}", id);

            var user = await _context.Users
                .Include(u => u.UserRoles)
                .FirstOrDefaultAsync(u => u.Id == id);

            if (user == null)
            {
                throw new InvalidOperationException($"User with ID {id} not found");
            }

            var oldValues = new
            {
                user.Email,
                user.FirstName,
                user.LastName,
                user.IsActive,
                Roles = user.UserRoles.Select(ur => ur.RoleId).ToList()
            };

            // Update user properties
            if (!string.IsNullOrEmpty(request.Email))
                user.Email = request.Email;
            if (request.FirstName != null)
                user.FirstName = request.FirstName;
            if (request.LastName != null)
                user.LastName = request.LastName;
            if (request.IsActive.HasValue)
                user.IsActive = request.IsActive.Value;

            user.UpdatedAt = DateTime.UtcNow;

            // Update user in Keycloak if exists
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                var keycloakUpdateRequest = new UpdateKeycloakUserRequest
                {
                    Email = request.Email,
                    FirstName = request.FirstName,
                    LastName = request.LastName,
                    Enabled = request.IsActive
                };

                await _keycloakService.UpdateUserAsync(user.KeycloakId, keycloakUpdateRequest);
            }

            // Update roles if specified
            if (request.RoleIds != null)
            {
                // Remove existing roles
                var existingUserRoles = await _context.UserRoles
                    .Where(ur => ur.UserId == id)
                    .ToListAsync();

                foreach (var userRole in existingUserRoles)
                {
                    var role = await _context.Roles.FindAsync(userRole.RoleId);
                    if (role != null && !string.IsNullOrEmpty(user.KeycloakId))
                    {
                        await _keycloakService.RemoveRoleFromUserAsync(user.KeycloakId, role.Name);
                    }
                }

                _context.UserRoles.RemoveRange(existingUserRoles);

                // Add new roles
                foreach (var roleId in request.RoleIds)
                {
                    var role = await _context.Roles.FindAsync(roleId);
                    if (role != null)
                    {
                        var userRole = new UserRole
                        {
                            UserId = id,
                            RoleId = roleId,
                            AssignedAt = DateTime.UtcNow
                        };
                        _context.UserRoles.Add(userRole);

                        // Assign role in Keycloak
                        if (!string.IsNullOrEmpty(user.KeycloakId))
                        {
                            await _keycloakService.AssignRoleToUserAsync(user.KeycloakId, role.Name);
                        }
                    }
                }
            }

            await _context.SaveChangesAsync();
            await transaction.CommitAsync();

            var newValues = new
            {
                user.Email,
                user.FirstName,
                user.LastName,
                user.IsActive,
                Roles = request.RoleIds ?? oldValues.Roles
            };

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Update",
                ResourceType = "User",
                ResourceId = user.Id.ToString(),
                OldValues = oldValues,
                NewValues = newValues
            });

            _logger.LogInformation("User {UserId} updated successfully", id);

            // Return updated user with roles
            var updatedUser = await GetUserByIdAsync(id);
            return updatedUser!;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error updating user {UserId}", id);
            throw;
        }
    }

    public async Task<bool> ActivateUserAsync(Guid id)
    {
        try
        {
            _logger.LogInformation("Activating user {UserId}", id);

            var user = await _context.Users.FindAsync(id);
            if (user == null)
            {
                _logger.LogWarning("User with ID {UserId} not found for activation", id);
                return false;
            }

            user.IsActive = true;
            user.UpdatedAt = DateTime.UtcNow;

            // Update in Keycloak
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                await _keycloakService.SetUserEnabledAsync(user.KeycloakId, true);
            }

            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Activate",
                ResourceType = "User",
                ResourceId = user.Id.ToString(),
                NewValues = new { IsActive = true }
            });

            _logger.LogInformation("User {UserId} activated successfully", id);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error activating user {UserId}", id);
            throw;
        }
    }

    public async Task<bool> DeactivateUserAsync(Guid id)
    {
        try
        {
            _logger.LogInformation("Deactivating user {UserId}", id);

            var user = await _context.Users.FindAsync(id);
            if (user == null)
            {
                _logger.LogWarning("User with ID {UserId} not found for deactivation", id);
                return false;
            }

            user.IsActive = false;
            user.UpdatedAt = DateTime.UtcNow;

            // Update in Keycloak
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                await _keycloakService.SetUserEnabledAsync(user.KeycloakId, false);
            }

            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Deactivate",
                ResourceType = "User",
                ResourceId = user.Id.ToString(),
                NewValues = new { IsActive = false }
            });

            _logger.LogInformation("User {UserId} deactivated successfully", id);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deactivating user {UserId}", id);
            throw;
        }
    }

    public async Task<bool> DeleteUserAsync(Guid id)
    {
        using var transaction = await _context.Database.BeginTransactionAsync();
        try
        {
            _logger.LogInformation("Deleting user {UserId}", id);

            var user = await _context.Users
                .Include(u => u.UserRoles)
                .FirstOrDefaultAsync(u => u.Id == id);

            if (user == null)
            {
                _logger.LogWarning("User with ID {UserId} not found for deletion", id);
                return false;
            }

            var oldValues = new
            {
                user.Username,
                user.Email,
                user.IsActive
            };

            // Delete from Keycloak first
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                await _keycloakService.DeleteUserAsync(user.KeycloakId);
            }

            // Remove user roles
            _context.UserRoles.RemoveRange(user.UserRoles);

            // Soft delete user (set IsActive to false instead of hard delete for audit purposes)
            user.IsActive = false;
            user.UpdatedAt = DateTime.UtcNow;

            await _context.SaveChangesAsync();
            await transaction.CommitAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Delete",
                ResourceType = "User",
                ResourceId = user.Id.ToString(),
                OldValues = oldValues
            });

            _logger.LogInformation("User {UserId} deleted successfully", id);
            return true;
        }
        catch (Exception ex)
        {
            await transaction.RollbackAsync();
            _logger.LogError(ex, "Error deleting user {UserId}", id);
            throw;
        }
    }

    public async Task<bool> AssignRoleAsync(Guid userId, Guid roleId)
    {
        try
        {
            _logger.LogInformation("Assigning role {RoleId} to user {UserId}", roleId, userId);

            var user = await _context.Users.FindAsync(userId);
            var role = await _context.Roles.FindAsync(roleId);

            if (user == null || role == null)
            {
                _logger.LogWarning("User {UserId} or role {RoleId} not found", userId, roleId);
                return false;
            }

            // Check if role is already assigned
            var existingUserRole = await _context.UserRoles
                .FirstOrDefaultAsync(ur => ur.UserId == userId && ur.RoleId == roleId);

            if (existingUserRole != null)
            {
                _logger.LogInformation("Role {RoleId} already assigned to user {UserId}", roleId, userId);
                return true;
            }

            // Assign role in Keycloak
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                var keycloakSuccess = await _keycloakService.AssignRoleToUserAsync(user.KeycloakId, role.Name);
                if (!keycloakSuccess)
                {
                    _logger.LogError("Failed to assign role {RoleName} to user {UserId} in Keycloak", role.Name, userId);
                    return false;
                }
            }

            // Assign role in local database
            var userRole = new UserRole
            {
                UserId = userId,
                RoleId = roleId,
                AssignedAt = DateTime.UtcNow
            };

            _context.UserRoles.Add(userRole);
            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = userId,
                Action = "Assign Role",
                ResourceType = "UserRole",
                ResourceId = $"{userId}:{roleId}",
                NewValues = new { RoleName = role.Name, RoleId = roleId }
            });

            _logger.LogInformation("Role {RoleId} assigned to user {UserId} successfully", roleId, userId);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error assigning role {RoleId} to user {UserId}", roleId, userId);
            throw;
        }
    }

    public async Task<bool> RemoveRoleAsync(Guid userId, Guid roleId)
    {
        try
        {
            _logger.LogInformation("Removing role {RoleId} from user {UserId}", roleId, userId);

            var user = await _context.Users.FindAsync(userId);
            var role = await _context.Roles.FindAsync(roleId);

            if (user == null || role == null)
            {
                _logger.LogWarning("User {UserId} or role {RoleId} not found", userId, roleId);
                return false;
            }

            var userRole = await _context.UserRoles
                .FirstOrDefaultAsync(ur => ur.UserId == userId && ur.RoleId == roleId);

            if (userRole == null)
            {
                _logger.LogInformation("Role {RoleId} not assigned to user {UserId}", roleId, userId);
                return true;
            }

            // Remove role from Keycloak
            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                await _keycloakService.RemoveRoleFromUserAsync(user.KeycloakId, role.Name);
            }

            // Remove role from local database
            _context.UserRoles.Remove(userRole);
            await _context.SaveChangesAsync();

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = userId,
                Action = "Remove Role",
                ResourceType = "UserRole",
                ResourceId = $"{userId}:{roleId}",
                OldValues = new { RoleName = role.Name, RoleId = roleId }
            });

            _logger.LogInformation("Role {RoleId} removed from user {UserId} successfully", roleId, userId);
            return true;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error removing role {RoleId} from user {UserId}", roleId, userId);
            throw;
        }
    }

    public async Task<IEnumerable<RoleDto>> GetUserRolesAsync(Guid userId)
    {
        try
        {
            var roles = await _context.UserRoles
                .Where(ur => ur.UserId == userId)
                .Include(ur => ur.Role)
                .Select(ur => ur.Role)
                .ToListAsync();

            return _mapper.Map<List<RoleDto>>(roles);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving roles for user {UserId}", userId);
            throw;
        }
    }

    public async Task<UserDto> SynchronizeWithKeycloakAsync(Guid userId)
    {
        try
        {
            _logger.LogInformation("Synchronizing user {UserId} with Keycloak", userId);

            var user = await _context.Users.FindAsync(userId);
            if (user == null)
            {
                throw new InvalidOperationException($"User with ID {userId} not found");
            }

            if (string.IsNullOrEmpty(user.KeycloakId))
            {
                _logger.LogWarning("User {UserId} does not have Keycloak ID", userId);
                return _mapper.Map<UserDto>(user);
            }

            // Get user from Keycloak
            var keycloakUser = await _keycloakService.GetUserByIdAsync(user.KeycloakId);
            if (keycloakUser == null)
            {
                _logger.LogWarning("User {UserId} not found in Keycloak with ID {KeycloakId}", userId, user.KeycloakId);
                return _mapper.Map<UserDto>(user);
            }

            // Update local user with Keycloak data
            var oldValues = new
            {
                user.Email,
                user.FirstName,
                user.LastName,
                user.IsActive
            };

            user.Email = keycloakUser.Email;
            user.FirstName = keycloakUser.FirstName;
            user.LastName = keycloakUser.LastName;
            user.IsActive = keycloakUser.Enabled;
            user.UpdatedAt = DateTime.UtcNow;

            await _context.SaveChangesAsync();

            var newValues = new
            {
                user.Email,
                user.FirstName,
                user.LastName,
                user.IsActive
            };

            // Log audit event
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = userId,
                Action = "Synchronize with Keycloak",
                ResourceType = "User",
                ResourceId = userId.ToString(),
                OldValues = oldValues,
                NewValues = newValues
            });

            _logger.LogInformation("User {UserId} synchronized with Keycloak successfully", userId);

            return await GetUserByIdAsync(userId) ?? throw new InvalidOperationException("Failed to retrieve synchronized user");
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing user {UserId} with Keycloak", userId);
            throw;
        }
    }

    public async Task UpdateLastLoginAsync(Guid userId)
    {
        try
        {
            var user = await _context.Users.FindAsync(userId);
            if (user != null)
            {
                user.LastLoginAt = DateTime.UtcNow;
                await _context.SaveChangesAsync();
                
                _logger.LogDebug("Updated last login for user {UserId}", userId);
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating last login for user {UserId}", userId);
            // Don't throw here as this is not critical
        }
    }
}