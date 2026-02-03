using Microsoft.AspNetCore.Mvc;
using UIConfigurationService.Application.DTOs;
using UIConfigurationService.Application.Services;
using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Controllers;

[ApiController]
[Route("api/v1/ui/preferences")]
public class UserPreferenceController : ControllerBase
{
    private readonly IUserPreferenceService _preferenceService;
    private readonly ILogger<UserPreferenceController> _logger;

    public UserPreferenceController(IUserPreferenceService preferenceService, ILogger<UserPreferenceController> logger)
    {
        _preferenceService = preferenceService;
        _logger = logger;
    }

    /// <summary>
    /// Get specific user preference
    /// </summary>
    [HttpGet("{userId:guid}/{objectType}/{preferenceType}")]
    public async Task<ActionResult<UserPreferenceDto>> GetUserPreference(
        Guid userId,
        [Required] string objectType,
        [Required] string preferenceType,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var preference = await _preferenceService.GetUserPreferenceAsync(userId, objectType, preferenceType, cancellationToken);
            if (preference == null)
            {
                return NotFound($"Preference '{preferenceType}' not found for user {userId} and object type '{objectType}'");
            }

            return Ok(preference);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
                preferenceType, userId, objectType);
            return StatusCode(500, "An error occurred while retrieving the preference");
        }
    }

    /// <summary>
    /// Get all preferences for a user
    /// </summary>
    [HttpGet("{userId:guid}")]
    public async Task<ActionResult<List<UserPreferenceDto>>> GetUserPreferences(
        Guid userId,
        [FromQuery] string? objectType = null,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var preferences = await _preferenceService.GetUserPreferencesAsync(userId, objectType, cancellationToken);
            return Ok(preferences);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType);
            return StatusCode(500, "An error occurred while retrieving preferences");
        }
    }

    /// <summary>
    /// Create or update user preference
    /// </summary>
    [HttpPost]
    public async Task<ActionResult<UserPreferenceDto>> CreateOrUpdatePreference(
        [FromBody] CreateUserPreferenceRequest request,
        CancellationToken cancellationToken = default)
    {
        try
        {
            if (!ModelState.IsValid)
            {
                return BadRequest(ModelState);
            }

            var preference = await _preferenceService.CreateOrUpdatePreferenceAsync(request, cancellationToken);
            
            return Ok(preference);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating/updating preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
                request.PreferenceType, request.UserId, request.ObjectType);
            return StatusCode(500, "An error occurred while saving the preference");
        }
    }

    /// <summary>
    /// Update existing user preference
    /// </summary>
    [HttpPut("{userId:guid}/{objectType}/{preferenceType}")]
    public async Task<ActionResult<UserPreferenceDto>> UpdatePreference(
        Guid userId,
        [Required] string objectType,
        [Required] string preferenceType,
        [FromBody] UpdateUserPreferenceRequest request,
        CancellationToken cancellationToken = default)
    {
        try
        {
            if (!ModelState.IsValid)
            {
                return BadRequest(ModelState);
            }

            var preference = await _preferenceService.UpdatePreferenceAsync(userId, objectType, preferenceType, request, cancellationToken);
            
            return Ok(preference);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
                preferenceType, userId, objectType);
            return StatusCode(500, "An error occurred while updating the preference");
        }
    }

    /// <summary>
    /// Delete specific user preference
    /// </summary>
    [HttpDelete("{userId:guid}/{objectType}/{preferenceType}")]
    public async Task<ActionResult> DeletePreference(
        Guid userId,
        [Required] string objectType,
        [Required] string preferenceType,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var deleted = await _preferenceService.DeletePreferenceAsync(userId, objectType, preferenceType, cancellationToken);
            if (!deleted)
            {
                return NotFound($"Preference '{preferenceType}' not found for user {userId} and object type '{objectType}'");
            }

            return NoContent();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
                preferenceType, userId, objectType);
            return StatusCode(500, "An error occurred while deleting the preference");
        }
    }

    /// <summary>
    /// Delete all preferences for a user
    /// </summary>
    [HttpDelete("{userId:guid}")]
    public async Task<ActionResult> DeleteAllUserPreferences(
        Guid userId,
        [FromQuery] string? objectType = null,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var deleted = await _preferenceService.DeleteAllUserPreferencesAsync(userId, objectType, cancellationToken);
            if (!deleted)
            {
                return NotFound($"No preferences found for user {userId}" + 
                    (string.IsNullOrEmpty(objectType) ? "" : $" and object type '{objectType}'"));
            }

            return NoContent();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting all preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType);
            return StatusCode(500, "An error occurred while deleting preferences");
        }
    }

    /// <summary>
    /// Get column preferences for user and object type
    /// </summary>
    [HttpGet("{userId:guid}/{objectType}/columns")]
    public async Task<ActionResult<Dictionary<string, object>>> GetColumnPreferences(
        Guid userId,
        [Required] string objectType,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var preferences = await _preferenceService.GetColumnPreferencesAsync(userId, objectType, cancellationToken);
            return Ok(preferences);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving column preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType);
            return StatusCode(500, "An error occurred while retrieving column preferences");
        }
    }

    /// <summary>
    /// Get sort preferences for user and object type
    /// </summary>
    [HttpGet("{userId:guid}/{objectType}/sort")]
    public async Task<ActionResult<Dictionary<string, object>>> GetSortPreferences(
        Guid userId,
        [Required] string objectType,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var preferences = await _preferenceService.GetSortPreferencesAsync(userId, objectType, cancellationToken);
            return Ok(preferences);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving sort preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType);
            return StatusCode(500, "An error occurred while retrieving sort preferences");
        }
    }

    /// <summary>
    /// Get filter preferences for user and object type
    /// </summary>
    [HttpGet("{userId:guid}/{objectType}/filters")]
    public async Task<ActionResult<Dictionary<string, object>>> GetFilterPreferences(
        Guid userId,
        [Required] string objectType,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var preferences = await _preferenceService.GetFilterPreferencesAsync(userId, objectType, cancellationToken);
            return Ok(preferences);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving filter preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType);
            return StatusCode(500, "An error occurred while retrieving filter preferences");
        }
    }

    /// <summary>
    /// Synchronize user preferences across sessions
    /// </summary>
    [HttpPost("{userId:guid}/sync")]
    public async Task<ActionResult> SynchronizePreferences(
        Guid userId,
        CancellationToken cancellationToken = default)
    {
        try
        {
            await _preferenceService.SynchronizePreferencesAsync(userId, cancellationToken);
            return Ok(new { message = "Preferences synchronized successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error synchronizing preferences for user {UserId}", userId);
            return StatusCode(500, "An error occurred while synchronizing preferences");
        }
    }
}