using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using FluentValidation;

namespace UserManagementService.Controllers;

/// <summary>
/// Controller for user management operations
/// </summary>
[ApiController]
[Route("api/[controller]")]
[Authorize]
public class UsersController : ControllerBase
{
    private readonly IUserService _userService;
    private readonly UserManagementService.Application.Interfaces.IAuthorizationService _authorizationService;
    private readonly IValidator<CreateUserRequest> _createUserValidator;
    private readonly ILogger<UsersController> _logger;

    public UsersController(
        IUserService userService,
        UserManagementService.Application.Interfaces.IAuthorizationService authorizationService,
        IValidator<CreateUserRequest> createUserValidator,
        ILogger<UsersController> logger)
    {
        _userService = userService;
        _authorizationService = authorizationService;
        _createUserValidator = createUserValidator;
        _logger = logger;
    }

    /// <summary>
    /// Gets all users with pagination and optional search
    /// </summary>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <param name="searchTerm">Optional search term</param>
    /// <returns>Paginated list of users</returns>
    [HttpGet]
    [ProducesResponseType(typeof(PagedResult<UserDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetUsers([FromQuery] int page = 1, [FromQuery] int pageSize = 10, [FromQuery] string? searchTerm = null)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Read"))
            {
                return Forbid();
            }

            var result = await _userService.GetUsersAsync(page, pageSize, searchTerm);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving users");
            return StatusCode(500, new { message = "An error occurred retrieving users" });
        }
    }

    /// <summary>
    /// Gets a user by ID
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>User details</returns>
    [HttpGet("{id}")]
    [ProducesResponseType(typeof(UserDto), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetUser(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Read"))
            {
                return Forbid();
            }

            var user = await _userService.GetUserByIdAsync(id);
            if (user == null)
            {
                return NotFound(new { message = $"User with ID {id} not found" });
            }

            return Ok(user);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving the user" });
        }
    }

    /// <summary>
    /// Creates a new user
    /// </summary>
    /// <param name="request">User creation request</param>
    /// <returns>Created user</returns>
    [HttpPost]
    [ProducesResponseType(typeof(UserDto), 201)]
    [ProducesResponseType(typeof(ValidationProblemDetails), 400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(409)]
    public async Task<IActionResult> CreateUser([FromBody] CreateUserRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Create"))
            {
                return Forbid();
            }

            // Validate request
            var validationResult = await _createUserValidator.ValidateAsync(request);
            if (!validationResult.IsValid)
            {
                return BadRequest(validationResult.Errors);
            }

            var user = await _userService.CreateUserAsync(request);
            return CreatedAtAction(nameof(GetUser), new { id = user.Id }, user);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Conflict creating user {Username}", request.Username);
            return Conflict(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating user {Username}", request.Username);
            return StatusCode(500, new { message = "An error occurred creating the user" });
        }
    }

    /// <summary>
    /// Updates an existing user
    /// </summary>
    /// <param name="id">User ID</param>
    /// <param name="request">User update request</param>
    /// <returns>Updated user</returns>
    [HttpPut("{id}")]
    [ProducesResponseType(typeof(UserDto), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> UpdateUser(Guid id, [FromBody] UpdateUserRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            var user = await _userService.UpdateUserAsync(id, request);
            return Ok(user);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "User {UserId} not found for update", id);
            return NotFound(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred updating the user" });
        }
    }

    /// <summary>
    /// Deletes a user
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>Deletion result</returns>
    [HttpDelete("{id}")]
    [ProducesResponseType(204)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> DeleteUser(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Delete"))
            {
                return Forbid();
            }

            var success = await _userService.DeleteUserAsync(id);
            if (!success)
            {
                return NotFound(new { message = $"User with ID {id} not found" });
            }

            return NoContent();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred deleting the user" });
        }
    }

    /// <summary>
    /// Activates a user account
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>Activation result</returns>
    [HttpPost("{id}/activate")]
    [ProducesResponseType(200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> ActivateUser(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            var success = await _userService.ActivateUserAsync(id);
            if (!success)
            {
                return NotFound(new { message = $"User with ID {id} not found" });
            }

            return Ok(new { message = "User activated successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error activating user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred activating the user" });
        }
    }

    /// <summary>
    /// Deactivates a user account
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>Deactivation result</returns>
    [HttpPost("{id}/deactivate")]
    [ProducesResponseType(200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> DeactivateUser(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            var success = await _userService.DeactivateUserAsync(id);
            if (!success)
            {
                return NotFound(new { message = $"User with ID {id} not found" });
            }

            return Ok(new { message = "User deactivated successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deactivating user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred deactivating the user" });
        }
    }

    /// <summary>
    /// Gets roles assigned to a user
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>List of user roles</returns>
    [HttpGet("{id}/roles")]
    [ProducesResponseType(typeof(IEnumerable<RoleDto>), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> GetUserRoles(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Read"))
            {
                return Forbid();
            }

            var user = await _userService.GetUserByIdAsync(id);
            if (user == null)
            {
                return NotFound(new { message = $"User with ID {id} not found" });
            }

            var roles = await _userService.GetUserRolesAsync(id);
            return Ok(roles);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving roles for user {UserId}", id);
            return StatusCode(500, new { message = "An error occurred retrieving user roles" });
        }
    }

    /// <summary>
    /// Assigns a role to a user
    /// </summary>
    /// <param name="id">User ID</param>
    /// <param name="request">Role assignment request</param>
    /// <returns>Assignment result</returns>
    [HttpPost("{id}/roles")]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> AssignRole(Guid id, [FromBody] AssignRoleRequest request)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            if (request.RoleId == Guid.Empty)
            {
                return BadRequest(new { message = "Role ID is required" });
            }

            var success = await _userService.AssignRoleAsync(id, request.RoleId);
            if (!success)
            {
                return NotFound(new { message = "User or role not found" });
            }

            return Ok(new { message = "Role assigned successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error assigning role {RoleId} to user {UserId}", request.RoleId, id);
            return StatusCode(500, new { message = "An error occurred assigning the role" });
        }
    }

    /// <summary>
    /// Removes a role from a user
    /// </summary>
    /// <param name="id">User ID</param>
    /// <param name="roleId">Role ID</param>
    /// <returns>Removal result</returns>
    [HttpDelete("{id}/roles/{roleId}")]
    [ProducesResponseType(200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> RemoveRole(Guid id, Guid roleId)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            var success = await _userService.RemoveRoleAsync(id, roleId);
            if (!success)
            {
                return NotFound(new { message = "User or role not found" });
            }

            return Ok(new { message = "Role removed successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error removing role {RoleId} from user {UserId}", roleId, id);
            return StatusCode(500, new { message = "An error occurred removing the role" });
        }
    }

    /// <summary>
    /// Synchronizes a user with Keycloak
    /// </summary>
    /// <param name="id">User ID</param>
    /// <returns>Synchronized user</returns>
    [HttpPost("{id}/sync")]
    [ProducesResponseType(typeof(UserDto), 200)]
    [ProducesResponseType(403)]
    [ProducesResponseType(404)]
    public async Task<IActionResult> SynchronizeUser(Guid id)
    {
        try
        {
            // Check authorization
            if (!await _authorizationService.AuthorizeAsync(User, "User", "Update"))
            {
                return Forbid();
            }

            var user = await _userService.SynchronizeWithKeycloakAsync(id);
            return Ok(user);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "User {UserId} not found for synchronization", id);
            return NotFound(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing user {UserId} with Keycloak", id);
            return StatusCode(500, new { message = "An error occurred synchronizing the user" });
        }
    }

    /// <summary>
    /// Gets current user profile
    /// </summary>
    /// <returns>Current user profile</returns>
    [HttpGet("me")]
    [ProducesResponseType(typeof(UserDto), 200)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> GetCurrentUser()
    {
        try
        {
            var userIdClaim = User.FindFirst(System.Security.Claims.ClaimTypes.NameIdentifier);
            if (userIdClaim == null || !Guid.TryParse(userIdClaim.Value, out var userId))
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var user = await _userService.GetUserByIdAsync(userId);
            if (user == null)
            {
                return NotFound(new { message = "Current user not found" });
            }

            return Ok(user);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving current user profile");
            return StatusCode(500, new { message = "An error occurred retrieving user profile" });
        }
    }

    /// <summary>
    /// Updates current user profile
    /// </summary>
    /// <param name="request">Profile update request</param>
    /// <returns>Updated user profile</returns>
    [HttpPut("me")]
    [ProducesResponseType(typeof(UserDto), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> UpdateCurrentUser([FromBody] UpdateProfileRequest request)
    {
        try
        {
            var userIdClaim = User.FindFirst(System.Security.Claims.ClaimTypes.NameIdentifier);
            if (userIdClaim == null || !Guid.TryParse(userIdClaim.Value, out var userId))
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var updateRequest = new UpdateUserRequest
            {
                Email = request.Email,
                FirstName = request.FirstName,
                LastName = request.LastName
                // Don't allow users to change their own active status or roles
            };

            var user = await _userService.UpdateUserAsync(userId, updateRequest);
            return Ok(user);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Current user not found for update");
            return NotFound(new { message = ex.Message });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating current user profile");
            return StatusCode(500, new { message = "An error occurred updating user profile" });
        }
    }
}

/// <summary>
/// Request model for role assignment
/// </summary>
public class AssignRoleRequest
{
    public Guid RoleId { get; set; }
}

/// <summary>
/// Request model for profile updates
/// </summary>
public class UpdateProfileRequest
{
    public string? Email { get; set; }
    public string? FirstName { get; set; }
    public string? LastName { get; set; }
}