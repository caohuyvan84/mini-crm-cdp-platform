using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;

namespace UserManagementService.Controllers;

/// <summary>
/// Controller for audit log operations
/// </summary>
[ApiController]
[Route("api/[controller]")]
[Authorize]
public class AuditController : ControllerBase
{
    private readonly IAuditService _auditService;
    private readonly UserManagementService.Application.Interfaces.IAuthorizationService _authorizationService;
    private readonly ILogger<AuditController> _logger;

    public AuditController(
        IAuditService auditService,
        UserManagementService.Application.Interfaces.IAuthorizationService authorizationService,
        ILogger<AuditController> logger)
    {
        _auditService = auditService;
        _authorizationService = authorizationService;
        _logger = logger;
    }

    /// <summary>
    /// Gets audit logs with filtering and pagination
    /// </summary>
    /// <param name="filter">Audit log filter parameters</param>
    /// <returns>Paginated list of audit logs</returns>
    [HttpGet]
    [ProducesResponseType(typeof(PagedResult<AuditLogDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetAuditLogs([FromQuery] AuditLogFilter filter)
    {
        try
        {
            // Check authorization (admin or user can view their own audit logs)
            var userId = _authorizationService.GetUserIdFromClaims(User);
            var isAdmin = await _authorizationService.AuthorizeAsync(User, "System", "Admin");
            
            if (!isAdmin)
            {
                // Non-admin users can only view their own audit logs
                if (!userId.HasValue || (filter.UserId.HasValue && filter.UserId.Value != userId.Value))
                {
                    return Forbid();
                }
                filter.UserId = userId.Value;
            }

            var result = await _auditService.GetAuditLogsAsync(filter);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving audit logs");
            return StatusCode(500, new { message = "An error occurred retrieving audit logs" });
        }
    }

    /// <summary>
    /// Gets audit logs for a specific user
    /// </summary>
    /// <param name="userId">User ID</param>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <returns>Paginated list of user audit logs</returns>
    [HttpGet("users/{userId}")]
    [ProducesResponseType(typeof(PagedResult<AuditLogDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetUserAuditLogs(Guid userId, [FromQuery] int page = 1, [FromQuery] int pageSize = 10)
    {
        try
        {
            // Check authorization (admin or user can view their own audit logs)
            var currentUserId = _authorizationService.GetUserIdFromClaims(User);
            var isAdmin = await _authorizationService.AuthorizeAsync(User, "System", "Admin");
            
            if (!isAdmin && (!currentUserId.HasValue || currentUserId.Value != userId))
            {
                return Forbid();
            }

            var result = await _auditService.GetUserAuditLogsAsync(userId, page, pageSize);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving audit logs for user {UserId}", userId);
            return StatusCode(500, new { message = "An error occurred retrieving user audit logs" });
        }
    }

    /// <summary>
    /// Gets audit logs for a specific resource
    /// </summary>
    /// <param name="resourceType">Resource type</param>
    /// <param name="resourceId">Resource ID</param>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <returns>Paginated list of resource audit logs</returns>
    [HttpGet("resources/{resourceType}/{resourceId}")]
    [ProducesResponseType(typeof(PagedResult<AuditLogDto>), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetResourceAuditLogs(string resourceType, string resourceId, [FromQuery] int page = 1, [FromQuery] int pageSize = 10)
    {
        try
        {
            // Check authorization (admin only for resource audit logs)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            var result = await _auditService.GetResourceAuditLogsAsync(resourceType, resourceId, page, pageSize);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving audit logs for resource {ResourceType}:{ResourceId}", resourceType, resourceId);
            return StatusCode(500, new { message = "An error occurred retrieving resource audit logs" });
        }
    }

    /// <summary>
    /// Exports audit logs to CSV format
    /// </summary>
    /// <param name="filter">Audit log filter parameters</param>
    /// <returns>CSV file with audit logs</returns>
    [HttpGet("export")]
    [ProducesResponseType(typeof(FileResult), 200)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> ExportAuditLogs([FromQuery] AuditLogFilter filter)
    {
        try
        {
            // Check authorization (admin only for export)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            var csvData = await _auditService.ExportAuditLogsAsync(filter);
            var fileName = $"audit_logs_{DateTime.UtcNow:yyyyMMdd_HHmmss}.csv";
            
            return File(csvData, "text/csv", fileName);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error exporting audit logs");
            return StatusCode(500, new { message = "An error occurred exporting audit logs" });
        }
    }

    /// <summary>
    /// Gets audit log statistics for a date range
    /// </summary>
    /// <param name="fromDate">Start date</param>
    /// <param name="toDate">End date</param>
    /// <returns>Audit log statistics</returns>
    [HttpGet("statistics")]
    [ProducesResponseType(typeof(AuditLogStatistics), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> GetAuditStatistics([FromQuery] DateTime fromDate, [FromQuery] DateTime toDate)
    {
        try
        {
            // Check authorization (admin only for statistics)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            if (fromDate >= toDate)
            {
                return BadRequest(new { message = "From date must be before to date" });
            }

            if ((toDate - fromDate).TotalDays > 365)
            {
                return BadRequest(new { message = "Date range cannot exceed 365 days" });
            }

            var statistics = await _auditService.GetAuditStatisticsAsync(fromDate, toDate);
            return Ok(statistics);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving audit statistics for period {FromDate} to {ToDate}", fromDate, toDate);
            return StatusCode(500, new { message = "An error occurred retrieving audit statistics" });
        }
    }

    /// <summary>
    /// Manually logs an audit event (for testing purposes)
    /// </summary>
    /// <param name="request">Audit log request</param>
    /// <returns>Log creation result</returns>
    [HttpPost]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> LogAuditEvent([FromBody] AuditLogRequest request)
    {
        try
        {
            // Check authorization (admin only for manual logging)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            if (string.IsNullOrEmpty(request.Action) || string.IsNullOrEmpty(request.ResourceType))
            {
                return BadRequest(new { message = "Action and resource type are required" });
            }

            // Set user ID from claims if not provided
            if (request.UserId == Guid.Empty)
            {
                var userId = _authorizationService.GetUserIdFromClaims(User);
                if (userId.HasValue)
                {
                    request.UserId = userId.Value;
                }
            }

            await _auditService.LogEventAsync(request);
            return Ok(new { message = "Audit event logged successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error logging manual audit event");
            return StatusCode(500, new { message = "An error occurred logging the audit event" });
        }
    }

    /// <summary>
    /// Purges old audit logs based on retention policy
    /// </summary>
    /// <param name="cutoffDate">Date before which logs should be purged</param>
    /// <returns>Purge operation result</returns>
    [HttpDelete("purge")]
    [ProducesResponseType(typeof(PurgeResult), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(403)]
    public async Task<IActionResult> PurgeOldAuditLogs([FromQuery] DateTime cutoffDate)
    {
        try
        {
            // Check authorization (admin only for purge operations)
            if (!await _authorizationService.AuthorizeAsync(User, "System", "Admin"))
            {
                return Forbid();
            }

            if (cutoffDate >= DateTime.UtcNow)
            {
                return BadRequest(new { message = "Cutoff date must be in the past" });
            }

            if ((DateTime.UtcNow - cutoffDate).TotalDays < 30)
            {
                return BadRequest(new { message = "Cannot purge logs less than 30 days old" });
            }

            var purgedCount = await _auditService.PurgeOldAuditLogsAsync(cutoffDate);
            
            return Ok(new PurgeResult
            {
                PurgedCount = purgedCount,
                CutoffDate = cutoffDate,
                PurgedAt = DateTime.UtcNow
            });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error purging old audit logs with cutoff date {CutoffDate}", cutoffDate);
            return StatusCode(500, new { message = "An error occurred purging old audit logs" });
        }
    }

    /// <summary>
    /// Gets current user's audit logs
    /// </summary>
    /// <param name="page">Page number (default: 1)</param>
    /// <param name="pageSize">Page size (default: 10)</param>
    /// <returns>Paginated list of current user's audit logs</returns>
    [HttpGet("me")]
    [ProducesResponseType(typeof(PagedResult<AuditLogDto>), 200)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> GetMyAuditLogs([FromQuery] int page = 1, [FromQuery] int pageSize = 10)
    {
        try
        {
            var userId = _authorizationService.GetUserIdFromClaims(User);
            if (!userId.HasValue)
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var result = await _auditService.GetUserAuditLogsAsync(userId.Value, page, pageSize);
            return Ok(result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving current user's audit logs");
            return StatusCode(500, new { message = "An error occurred retrieving your audit logs" });
        }
    }
}

/// <summary>
/// Result of purge operation
/// </summary>
public class PurgeResult
{
    public int PurgedCount { get; set; }
    public DateTime CutoffDate { get; set; }
    public DateTime PurgedAt { get; set; }
}