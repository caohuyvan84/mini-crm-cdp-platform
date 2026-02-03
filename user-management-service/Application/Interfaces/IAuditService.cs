using UserManagementService.Application.DTOs;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for audit logging operations
/// </summary>
public interface IAuditService
{
    /// <summary>
    /// Logs an audit event
    /// </summary>
    Task LogEventAsync(AuditLogRequest request);

    /// <summary>
    /// Gets audit logs with pagination and filtering
    /// </summary>
    Task<PagedResult<AuditLogDto>> GetAuditLogsAsync(AuditLogFilter filter);

    /// <summary>
    /// Gets audit logs for a specific user
    /// </summary>
    Task<PagedResult<AuditLogDto>> GetUserAuditLogsAsync(Guid userId, int page = 1, int pageSize = 10);

    /// <summary>
    /// Gets audit logs for a specific resource
    /// </summary>
    Task<PagedResult<AuditLogDto>> GetResourceAuditLogsAsync(string resourceType, string resourceId, int page = 1, int pageSize = 10);

    /// <summary>
    /// Exports audit logs to CSV format
    /// </summary>
    Task<byte[]> ExportAuditLogsAsync(AuditLogFilter filter);

    /// <summary>
    /// Gets audit log statistics
    /// </summary>
    Task<AuditLogStatistics> GetAuditStatisticsAsync(DateTime fromDate, DateTime toDate);

    /// <summary>
    /// Purges old audit logs based on retention policy
    /// </summary>
    Task<int> PurgeOldAuditLogsAsync(DateTime cutoffDate);
}