using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;

namespace UserManagementService.Controllers;

/// <summary>
/// Controller for role management operations
/// </summary>
[ApiController]
[Route("api/[controller]")]
[Authorize]
public class RolesController : ControllerBase
{
    private readonly IRoleService _roleService;
    private readonly UserManagementService.Application.Interfaces.IAuthorizationService _authorizationService;
    private readonly ILogger<RolesController> _logger;

    public RolesController(
        IRoleService roleService,
        UserManagementService.Application.Interfaces.IAuthorizationService authorizationService,
        ILogger<RolesController> logger)
    {
        _roleService = roleService;
        _authorizationService = authorizationService;
        _logger = logger;
    }

    /// <summary>
    /// Gets all roles with pagination and optional search
    /// </summary>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <param name="searchTerm">Optional search term</param>
    /// <returns>Paginated list of roles</returns>
    [HttpGet]
    [ProducesResponseType(typeof(PagedResult<RoleDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetRoles([FromQuery] int page = 1, [FromQuery] int pageSize = 10, [FromQuery] string? searchTerm = null)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Read"))
            {
                return Forbid();
            }

            var result = await _roleService.GetRolesAsync(page, pageSize, searchTerm);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving roles");
            return StatusCode(500, new { message = "An error occurred retrieving roles" });
        }
    }

    /// <summary>
    /// Gets a role by ID
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <returns>Role details</returns>
    [HttpGet("{id}")]
    [ProducesResponseType(typeof(RoleDto), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetRole(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Read"))
            {
                return Forbid();
            }

            var role = await _roleService.GetRoleByIdAsync(id);
            if (role == null)
            {
                return NotFound(new { message = $"Role with ID {id} not found" });
            }

            return Ok(role);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving role {RoleId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving the role" });
        }
    }

    /// <summary>
    /// Creates a new role
    /// </summary>
    /// <param name="request">Role creation request</param>
    /// <returns>Created role</returns>
    [HttpPost]
    [ProducesResponseType(typeof(RoleDto), 201)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> CreateRole([FromBody] CreateRoleRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Create"))
            {
                return Forbid();
            }

            if (string.IsNullOrEmpty(request.Name))
            {
                return BadRequest(new { message = "Role name is required" });
            }

            var role = await _roleService.CreateRoleAsync(request);
            return CreatedAtAction(nameof(GetRole), new { id = role.Id }, role);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Conflict creating role {RoleName}", request.Name);
            return Conflict(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating role {RoleName}", request.Name);
            return StatusCode(500, new { message = "An error occurred creating the role" });
        }
    }

    /// <summary>
    /// Updates an existing role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <param name="request">Role update request</param>
    /// <returns>Updated role</returns>
    [HttpPut("{id}")]
    [ProducesResponseType(typeof(RoleDto), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> UpdateRole(Guid id, [FromBody] UpdateRoleRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Update"))
            {
                return Forbid();
            }

            var role = await _roleService.UpdateRoleAsync(id, request);
            return Ok(role);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Role {RoleId} not found for update", id);
            return NotFound(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating role {RoleId}", id);
            return StatusCode(500, new { message = "An error occurred updating the role" });
        }
    }

    /// <summary>
    /// Deletes a role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <returns>Deletion result</returns>
    [HttpDelete("{id}")]
    [ProducesResponseType(204)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> DeleteRole(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Delete"))
            {
                return Forbid();
            }

            var success = await _roleService.DeleteRoleAsync(id);
            if (!success)
            {
                return NotFound(new { message = $"Role with ID {id} not found" });
            }

            return NoContent();
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Cannot delete role {RoleId}", id);
            return Conflict(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting role {RoleId}", id);
            return StatusCode(500, new { message = "An error occurred deleting the role" });
        }
    }

    /// <summary>
    /// Gets permissions assigned to a role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <returns>List of role permissions</returns>
    [HttpGet("{id}/permissions")]
    [ProducesResponseType(typeof(IEnumerable<PermissionDto>), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetRolePermissions(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Read"))
            {
                return Forbid();
            }

            var role = await _roleService.GetRoleByIdAsync(id);
            if (role == null)
            {
                return NotFound(new { message = $"Role with ID {id} not found" });
            }

            var permissions = await _roleService.GetRolePermissionsAsync(id);
            return Ok(permissions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions for role {RoleId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving role permissions" });
        }
    }

    /// <summary>
    /// Assigns a permission to a role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <param name="request">Permission assignment request</param>
    /// <returns>Assignment result</returns>
    [HttpPost("{id}/permissions")]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> AssignPermission(Guid id, [FromBody] AssignPermissionRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Assign"))
            {
                return Forbid();
            }

            if (request.PermissionId == Guid.Empty)
            {
                return BadRequest(new { message = "Permission ID is required" });
            }

            var success = await _roleService.AssignPermissionAsync(id, request.PermissionId);
            if (!success)
            {
                return NotFound(new { message = "Role or permission not found" });
            }

            return Ok(new { message = "Permission assigned successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error assigning permission {PermissionId} to role {RoleId}", request.PermissionId, id);
            return StatusCode(500, new { message = "An error occurred assigning the permission" });
        }
    }

    /// <summary>
    /// Removes a permission from a role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <param name="permissionId">Permission ID</param>
    /// <returns>Removal result</returns>
    [HttpDelete("{id}/permissions/{permissionId}")]
    [ProducesResponseType(200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> RemovePermission(Guid id, Guid permissionId)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Assign"))
            {
                return Forbid();
            }

            var success = await _roleService.RemovePermissionAsync(id, permissionId);
            if (!success)
            {
                return NotFound(new { message = "Role or permission not found" });
            }

            return Ok(new { message = "Permission removed successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error removing permission {PermissionId} from role {RoleId}", permissionId, id);
            return StatusCode(500, new { message = "An error occurred removing the permission" });
        }
    }

    /// <summary>
    /// Gets users assigned to a role
    /// </summary>
    /// <param name="id">Role ID</param>
    /// <returns>List of users with this role</returns>
    [HttpGet("{id}/users")]
    [ProducesResponseType(typeof(IEnumerable<UserDto>), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetRoleUsers(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Role", "Read"))
            {
                return Forbid();
            }

            var role = await _roleService.GetRoleByIdAsync(id);
            if (role == null)
            {
                return NotFound(new { message = $"Role with ID {id} not found" });
            }

            var users = await _roleService.GetRoleUsersAsync(id);
            return Ok(users);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving users for role {RoleId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving role users" });
        }
    }

    /// <summary>
    /// Synchronizes roles with Keycloak
    /// </summary>
    /// <returns>Synchronization result</returns>
    [HttpPost("sync")]
    [ProducesResponseType(200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> SynchronizeRoles()
    {
        try
        {
            // Check authorization (admin only)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            await _roleService.SynchronizeRolesWithKeycloakAsync();
            return Ok(new { message = "Roles synchronized successfully with Keycloak" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing roles with Keycloak");
            return StatusCode(500, new { message = "An error occurred synchronizing roles" });
        }
    }
}

/// <summary>
/// Request model for permission assignment
/// </summary>
public class AssignPermissionRequest
{
    public Guid PermissionId { get; set; }
}