using Microsoft.AspNetCore.Mvc;
using UIConfigurationService.Application.DTOs;
using UIConfigurationService.Application.Services;
using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Controllers;

[ApiController]
[Route("api/v1/ui/layouts")]
public class UILayoutController : ControllerBase
{
    private readonly IUILayoutService _layoutService;
    private readonly ILogger<UILayoutController> _logger;

    public UILayoutController(IUILayoutService layoutService, ILogger<UILayoutController> logger)
    {
        _layoutService = layoutService;
        _logger = logger;
    }

    /// <summary>
    /// Get layout by ID
    /// </summary>
    [HttpGet("{id:guid}")]
    public async Task<ActionResult<UILayoutDto>> GetLayout(Guid id, CancellationToken cancellationToken = default)
    {
        try
        {
            var layout = await _layoutService.GetLayoutAsync(id, cancellationToken);
            if (layout == null)
            {
                return NotFound($"Layout with ID {id} not found");
            }

            return Ok(layout);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving layout {LayoutId}", id);
            return StatusCode(500, "An error occurred while retrieving the layout");
        }
    }

    /// <summary>
    /// Get layout by object type and name
    /// </summary>
    [HttpGet("{objectType}/{name}")]
    public async Task<ActionResult<UILayoutDto>> GetLayout(
        [Required] string objectType, 
        [Required] string name, 
        CancellationToken cancellationToken = default)
    {
        try
        {
            var layout = await _layoutService.GetLayoutAsync(objectType, name, cancellationToken);
            if (layout == null)
            {
                return NotFound($"Layout '{name}' not found for object type '{objectType}'");
            }

            return Ok(layout);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving layout {LayoutName} for object type {ObjectType}", name, objectType);
            return StatusCode(500, "An error occurred while retrieving the layout");
        }
    }

    /// <summary>
    /// Get default layout for object type
    /// </summary>
    [HttpGet("{objectType}/default")]
    public async Task<ActionResult<UILayoutDto>> GetDefaultLayout(
        [Required] string objectType, 
        CancellationToken cancellationToken = default)
    {
        try
        {
            var layout = await _layoutService.GetDefaultLayoutAsync(objectType, cancellationToken);
            if (layout == null)
            {
                return NotFound($"No default layout found for object type '{objectType}'");
            }

            return Ok(layout);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving default layout for object type {ObjectType}", objectType);
            return StatusCode(500, "An error occurred while retrieving the default layout");
        }
    }

    /// <summary>
    /// Get all layouts for object type
    /// </summary>
    [HttpGet]
    public async Task<ActionResult<List<UILayoutDto>>> GetLayoutsForObjectType(
        [FromQuery, Required] string objectType,
        [FromQuery] string? role = null,
        CancellationToken cancellationToken = default)
    {
        try
        {
            List<UILayoutDto> layouts;
            
            if (!string.IsNullOrEmpty(role))
            {
                layouts = await _layoutService.GetLayoutsForRoleAsync(objectType, role, cancellationToken);
            }
            else
            {
                layouts = await _layoutService.GetLayoutsForObjectTypeAsync(objectType, cancellationToken);
            }

            return Ok(layouts);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving layouts for object type {ObjectType} and role {Role}", objectType, role);
            return StatusCode(500, "An error occurred while retrieving layouts");
        }
    }

    /// <summary>
    /// Create new layout
    /// </summary>
    [HttpPost]
    public async Task<ActionResult<UILayoutDto>> CreateLayout(
        [FromBody] CreateUILayoutRequest request,
        CancellationToken cancellationToken = default)
    {
        try
        {
            if (!ModelState.IsValid)
            {
                return BadRequest(ModelState);
            }

            // TODO: Get user ID from JWT token
            var createdBy = Guid.NewGuid(); // Placeholder - should come from authentication

            var layout = await _layoutService.CreateLayoutAsync(request, createdBy, cancellationToken);
            
            return CreatedAtAction(
                nameof(GetLayout), 
                new { id = layout.Id }, 
                layout);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid operation while creating layout");
            return Conflict(ex.Message);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating layout for object type {ObjectType}", request.ObjectType);
            return StatusCode(500, "An error occurred while creating the layout");
        }
    }

    /// <summary>
    /// Update existing layout
    /// </summary>
    [HttpPut("{id:guid}")]
    public async Task<ActionResult<UILayoutDto>> UpdateLayout(
        Guid id,
        [FromBody] CreateUILayoutRequest request,
        CancellationToken cancellationToken = default)
    {
        try
        {
            if (!ModelState.IsValid)
            {
                return BadRequest(ModelState);
            }

            // TODO: Get user ID from JWT token
            var updatedBy = Guid.NewGuid(); // Placeholder - should come from authentication

            var layout = await _layoutService.UpdateLayoutAsync(id, request, updatedBy, cancellationToken);
            
            return Ok(layout);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid operation while updating layout {LayoutId}", id);
            return ex.Message.Contains("not found") ? NotFound(ex.Message) : Conflict(ex.Message);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating layout {LayoutId}", id);
            return StatusCode(500, "An error occurred while updating the layout");
        }
    }

    /// <summary>
    /// Delete layout
    /// </summary>
    [HttpDelete("{id:guid}")]
    public async Task<ActionResult> DeleteLayout(Guid id, CancellationToken cancellationToken = default)
    {
        try
        {
            var deleted = await _layoutService.DeleteLayoutAsync(id, cancellationToken);
            if (!deleted)
            {
                return NotFound($"Layout with ID {id} not found");
            }

            return NoContent();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting layout {LayoutId}", id);
            return StatusCode(500, "An error occurred while deleting the layout");
        }
    }

    /// <summary>
    /// Set layout as default for object type
    /// </summary>
    [HttpPost("{id:guid}/set-default")]
    public async Task<ActionResult<UILayoutDto>> SetDefaultLayout(Guid id, CancellationToken cancellationToken = default)
    {
        try
        {
            var layout = await _layoutService.SetDefaultLayoutAsync(id, cancellationToken);
            return Ok(layout);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid operation while setting default layout {LayoutId}", id);
            return NotFound(ex.Message);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error setting default layout {LayoutId}", id);
            return StatusCode(500, "An error occurred while setting the default layout");
        }
    }
}