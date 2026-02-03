using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;

namespace UserManagementService.Controllers;

/// <summary>
/// Controller for permission management operations
/// </summary>
[ApiController]
[Route("api/[controller]")]
[Authorize]
public class PermissionsController : ControllerBase
{
    private readonly IPermissionService _permissionService;
    private readonly UserManagementService.Application.Interfaces.IAuthorizationService _authorizationService;
    private readonly ILogger<PermissionsController> _logger;

    public PermissionsController(
        IPermissionService permissionService,
        UserManagementService.Application.Interfaces.IAuthorizationService authorizationService,
        ILogger<PermissionsController> logger)
    {
        _permissionService = permissionService;
        _authorizationService = authorizationService;
        _logger = logger;
    }

    /// <summary>
    /// Gets all permissions with pagination and optional search
    /// </summary>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <param name="searchTerm">Optional search term</param>
    /// <returns>Paginated list of permissions</returns>
    [HttpGet]
    [ProducesResponseType(typeof(PagedResult<PermissionDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetPermissions([FromQuery] int page = 1, [FromQuery] int pageSize = 10, [FromQuery] string? searchTerm = null)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Read"))
            {
                return Forbid();
            }

            var result = await _permissionService.GetPermissionsAsync(page, pageSize, searchTerm);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions");
            return StatusCode(500, new { message = "An error occurred retrieving permissions" });
        }
    }

    /// <summary>
    /// Gets a permission by ID
    /// </summary>
    /// <param name="id">Permission ID</param>
    /// <returns>Permission details</returns>
    [HttpGet("{id}")]
    [ProducesResponseType(typeof(PermissionDto), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetPermission(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Read"))
            {
                return Forbid();
            }

            var permission = await _permissionService.GetPermissionByIdAsync(id);
            if (permission == null)
            {
                return NotFound(new { message = $"Permission with ID {id} not found" });
            }

            return Ok(permission);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permission {PermissionId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving the permission" });
        }
    }

    /// <summary>
    /// Gets permissions by resource
    /// </summary>
    /// <param name="resource">Resource name</param>
    /// <returns>List of permissions for the resource</returns>
    [HttpGet("by-resource/{resource}")]
    [ProducesResponseType(typeof(IEnumerable<PermissionDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetPermissionsByResource(string resource)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Read"))
            {
                return Forbid();
            }

            var permissions = await _permissionService.GetPermissionsByResourceAsync(resource);
            return Ok(permissions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving permissions for resource {Resource}", resource);
            return StatusCode(500, new { message = "An error occurred retrieving permissions for the resource" });
        }
    }

    /// <summary>
    /// Creates a new permission
    /// </summary>
    /// <param name="request">Permission creation request</param>
    /// <returns>Created permission</returns>
    [HttpPost]
    [ProducesResponseType(typeof(PermissionDto), 201)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> CreatePermission([FromBody] CreatePermissionRequest request)
    {
        try
        {
            // Check authorization (admin only)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            if (string.IsNullOrEmpty(request.Resource) || string.IsNullOrEmpty(request.Action))
            {
                return BadRequest(new { message = "Resource and action are required" });
            }

            var permission = await _permissionService.CreatePermissionAsync(request);
            return CreatedAtAction(nameof(GetPermission), new { id = permission.Id }, permission);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Conflict creating permission {Resource}:{Action}", request.Resource, request.Action);
            return Conflict(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating permission {Resource}:{Action}", request.Resource, request.Action);
            return StatusCode(500, new { message = "An error occurred creating the permission" });
        }
    }

    /// <summary>
    /// Updates an existing permission
    /// </summary>
    /// <param name="id">Permission ID</param>
    /// <param name="request">Permission update request</param>
    /// <returns>Updated permission</returns>
    [HttpPut("{id}")]
    [ProducesResponseType(typeof(PermissionDto), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> UpdatePermission(Guid id, [FromBody] UpdatePermissionRequest request)
    {
        try
        {
            // Check authorization (admin only)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            var permission = await _permissionService.UpdatePermissionAsync(id, request);
            return Ok(permission);
        }
        catch (InvalidOperationException ex)
        {
            if (ex.Message.Contains("not found"))
            {
                _logger.LogWarning(ex, "Permission {PermissionId} not found for update", id);
                return NotFound(new { message = ex.Message });
            }
            else
            {
                _logger.LogWarning(ex, "Conflict updating permission {PermissionId}", id);
                return Conflict(new { message = ex.Message });
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating permission {PermissionId}", id);
            return StatusCode(500, new { message = "An error occurred updating the permission" });
        }
    }

    /// <summary>
    /// Deletes a permission
    /// </summary>
    /// <param name="id">Permission ID</param>
    /// <returns>Deletion result</returns>
    [HttpDelete("{id}")]
    [ProducesResponseType(204)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> DeletePermission(Guid id)
    {
        try
        {
            // Check authorization (admin only)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            var success = await _permissionService.DeletePermissionAsync(id);
            if (!success)
            {
                return NotFound(new { message = $"Permission with ID {id} not found" });
            }

            return NoContent();
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Cannot delete permission {PermissionId}", id);
            return Conflict(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting permission {PermissionId}", id);
            return StatusCode(500, new { message = "An error occurred deleting the permission" });
        }
    }

    /// <summary>
    /// Gets all available resources
    /// </summary>
    /// <returns>List of resources</returns>
    [HttpGet("resources")]
    [ProducesResponseType(typeof(IEnumerable<string>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetResources()
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Read"))
            {
                return Forbid();
            }

            var resources = await _permissionService.GetResourcesAsync();
            return Ok(resources);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving resources");
            return StatusCode(500, new { message = "An error occurred retrieving resources" });
        }
    }

    /// <summary>
    /// Gets all available actions for a resource
    /// </summary>
    /// <param name="resource">Resource name</param>
    /// <returns>List of actions</returns>
    [HttpGet("resources/{resource}/actions")]
    [ProducesResponseType(typeof(IEnumerable<string>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetActionsForResource(string resource)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "Permission", "Read"))
            {
                return Forbid();
            }

            var actions = await _permissionService.GetActionsForResourceAsync(resource);
            return Ok(actions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving actions for resource {Resource}", resource);
            return StatusCode(500, new { message = "An error occurred retrieving actions for the resource" });
        }
    }

    /// <summary>
    /// Gets current user's permissions
    /// </summary>
    /// <returns>List of user permissions</returns>
    [HttpGet("me")]
    [ProducesResponseType(typeof(IEnumerable<PermissionDto>), 200)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> GetMyPermissions()
    {
        try
        {
            var userId = _authorizationService.GetUserIdFromClaims(User);
            if (!userId.HasValue)
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var permissions = await _authorizationService.GetUserPermissionsAsync(userId.Value);
            return Ok(permissions);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving current user permissions");
            return StatusCode(500, new { message = "An error occurred retrieving user permissions" });
        }
    }

    /// <summary>
    /// Checks if current user has a specific permission
    /// </summary>
    /// <param name="resource">Resource name</param>
    /// <param name="action">Action name</param>
    /// <returns>Permission check result</returns>
    [HttpGet("me/check")]
    [ProducesResponseType(typeof(PermissionCheckResult), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> CheckMyPermission([FromQuery] string resource, [FromQuery] string action)
    {
        try
        {
            if (string.IsNullOrEmpty(resource) || string.IsNullOrEmpty(action))
            {
                return BadRequest(new { message = "Resource and action are required" });
            }

            var userId = _authorizationService.GetUserIdFromClaims(User);
            if (!userId.HasValue)
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var hasPermission = await _authorizationService.HasPermissionAsync(userId.Value, resource, action);
            
            return Ok(new PermissionCheckResult
            {
                Resource = resource,
                Action = action,
                HasPermission = hasPermission
            });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error checking permission {Resource}:{Action} for current user", resource, action);
            return StatusCode(500, new { message = "An error occurred checking permission" });
        }
    }
}

/// <summary>
/// Result of permission check operation
/// </summary>
public class PermissionCheckResult
{
    public string Resource { get; set; } = string.Empty;
    public string Action { get; set; } = string.Empty;
    public bool HasPermission { get; set; }
}