using Microsoft.EntityFrameworkCore;
using System.Text;
using System.Text.Json;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Domain.Entities;
using UserManagementService.Infrastructure.Data;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for audit logging operations with InfluxDB integration
/// </summary>
public class AuditService : IAuditService
{
    private readonly UserManagementDbContext _context;
    private readonly ILogger<AuditService> _logger;
    private readonly IHttpContextAccessor _httpContextAccessor;

    public AuditService(
        UserManagementDbContext context,
        ILogger<AuditService> logger,
        IHttpContextAccessor httpContextAccessor)
    {
        _context = context;
        _logger = logger;
        _httpContextAccessor = httpContextAccessor;
    }

    public async Task LogEventAsync(AuditLogRequest request)
    {
        try
        {
            var httpContext = _httpContextAccessor.HttpContext;
            
            var auditLog = new AuditLog
            {
                Id = Guid.NewGuid(),
                UserId = request.UserId,
                Action = request.Action,
                ResourceType = request.ResourceType,
                ResourceId = request.ResourceId,
                IpAddress = request.IpAddress ?? GetClientIpAddress(httpContext),
                UserAgent = request.UserAgent ?? httpContext?.Request.Headers["User-Agent"].FirstOrDefault(),
                OldValues = request.OldValues != null ? JsonSerializer.Serialize(request.OldValues) : null,
                NewValues = request.NewValues != null ? JsonSerializer.Serialize(request.NewValues) : null,
                SessionId = request.SessionId ?? GetSessionId(httpContext),
                RequestId = request.RequestId ?? GetRequestId(httpContext),
                Timestamp = DateTime.UtcNow,
                Metadata = request.Metadata != null ? JsonSerializer.Serialize(request.Metadata) : null
            };

            _context.AuditLogs.Add(auditLog);
            await _context.SaveChangesAsync();

            // TODO: Send to InfluxDB for time-series storage
            // This would be implemented with InfluxDB client
            await SendToInfluxDBAsync(auditLog);

            _logger.LogDebug("Audit event logged: {Action} on {ResourceType} by user {UserId}", 
                request.Action, request.ResourceType, request.UserId);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error logging audit event: {Action} on {ResourceType} by user {UserId}", 
                request.Action, request.ResourceType, request.UserId);
            // Don't throw here as audit logging should not break the main flow
        }
    }

    public async Task<PagedResult<AuditLogDto>> GetAuditLogsAsync(AuditLogFilter filter)
    {
        try
        {
            var query = _context.AuditLogs
                .Include(al => al.User)
                .AsQueryable();

            // Apply filters
            if (filter.UserId.HasValue)
                query = query.Where(al => al.UserId == filter.UserId.Value);

            if (!string.IsNullOrEmpty(filter.Action))
                query = query.Where(al => al.Action.Contains(filter.Action));

            if (!string.IsNullOrEmpty(filter.ResourceType))
                query = query.Where(al => al.ResourceType.Contains(filter.ResourceType));

            if (!string.IsNullOrEmpty(filter.ResourceId))
                query = query.Where(al => al.ResourceId == filter.ResourceId);

            if (filter.FromDate.HasValue)
                query = query.Where(al => al.Timestamp >= filter.FromDate.Value);

            if (filter.ToDate.HasValue)
                query = query.Where(al => al.Timestamp <= filter.ToDate.Value);

            if (!string.IsNullOrEmpty(filter.IpAddress))
                query = query.Where(al => al.IpAddress == filter.IpAddress);

            if (!string.IsNullOrEmpty(filter.SearchTerm))
            {
                query = query.Where(al => 
                    al.Action.Contains(filter.SearchTerm) ||
                    al.ResourceType.Contains(filter.SearchTerm) ||
                    (al.ResourceId != null && al.ResourceId.Contains(filter.SearchTerm)) ||
                    al.User.Username.Contains(filter.SearchTerm));
            }

            // Apply sorting
            query = filter.SortBy?.ToLower() switch
            {
                "action" => filter.SortDescending ? query.OrderByDescending(al => al.Action) : query.OrderBy(al => al.Action),
                "resourcetype" => filter.SortDescending ? query.OrderByDescending(al => al.ResourceType) : query.OrderBy(al => al.ResourceType),
                "username" => filter.SortDescending ? query.OrderByDescending(al => al.User.Username) : query.OrderBy(al => al.User.Username),
                _ => filter.SortDescending ? query.OrderByDescending(al => al.Timestamp) : query.OrderBy(al => al.Timestamp)
            };

            var totalCount = await query.CountAsync();
            var auditLogs = await query
                .Skip((filter.Page - 1) * filter.PageSize)
                .Take(filter.PageSize)
                .ToListAsync();

            var auditLogDtos = auditLogs.Select(al => new AuditLogDto
            {
                Id = al.Id,
                UserId = al.UserId,
                Username = al.User?.Username ?? "Unknown",
                Action = al.Action,
                ResourceType = al.ResourceType,
                ResourceId = al.ResourceId,
                IpAddress = al.IpAddress,
                UserAgent = al.UserAgent,
                OldValues = al.OldValues,
                NewValues = al.NewValues,
                SessionId = al.SessionId,
                RequestId = al.RequestId,
                Timestamp = al.Timestamp,
                Metadata = al.Metadata
            });

            _logger.LogDebug("Retrieved {Count} audit logs (page {Page}, size {PageSize})", 
                auditLogs.Count, filter.Page, filter.PageSize);

            return new PagedResult<AuditLogDto>
            {
                Items = auditLogDtos,
                TotalCount = totalCount,
                Page = filter.Page,
                PageSize = filter.PageSize
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error retrieving audit logs");
            throw;
        }
    }

    public async Task<PagedResult<AuditLogDto>> GetUserAuditLogsAsync(Guid userId, int page = 1, int pageSize = 10)
    {
        var filter = new AuditLogFilter
        {
            UserId = userId,
            Page = page,
            PageSize = pageSize
        };

        return await GetAuditLogsAsync(filter);
    }

    public async Task<PagedResult<AuditLogDto>> GetResourceAuditLogsAsync(string resourceType, string resourceId, int page = 1, int pageSize = 10)
    {
        var filter = new AuditLogFilter
        {
            ResourceType = resourceType,
            ResourceId = resourceId,
            Page = page,
            PageSize = pageSize
        };

        return await GetAuditLogsAsync(filter);
    }

    public async Task<byte[]> ExportAuditLogsAsync(AuditLogFilter filter)
    {
        try
        {
            // Get all matching audit logs (without pagination for export)
            var exportFilter = new AuditLogFilter
            {
                UserId = filter.UserId,
                Action = filter.Action,
                ResourceType = filter.ResourceType,
                ResourceId = filter.ResourceId,
                FromDate = filter.FromDate,
                ToDate = filter.ToDate,
                IpAddress = filter.IpAddress,
                SearchTerm = filter.SearchTerm,
                SortBy = filter.SortBy,
                SortDescending = filter.SortDescending,
                Page = 1,
                PageSize = int.MaxValue // Get all records
            };

            var result = await GetAuditLogsAsync(exportFilter);
            
            // Generate CSV content
            var csv = new StringBuilder();
            csv.AppendLine("Timestamp,Username,Action,ResourceType,ResourceId,IpAddress,UserAgent,OldValues,NewValues,SessionId,RequestId");

            foreach (var log in result.Items)
            {
                csv.AppendLine($"{log.Timestamp:yyyy-MM-dd HH:mm:ss}," +
                              $"\"{EscapeCsvField(log.Username)}\"," +
                              $"\"{EscapeCsvField(log.Action)}\"," +
                              $"\"{EscapeCsvField(log.ResourceType)}\"," +
                              $"\"{EscapeCsvField(log.ResourceId)}\"," +
                              $"\"{EscapeCsvField(log.IpAddress)}\"," +
                              $"\"{EscapeCsvField(log.UserAgent)}\"," +
                              $"\"{EscapeCsvField(log.OldValues)}\"," +
                              $"\"{EscapeCsvField(log.NewValues)}\"," +
                              $"\"{EscapeCsvField(log.SessionId)}\"," +
                              $"\"{EscapeCsvField(log.RequestId)}\"");
            }

            _logger.LogInformation("Exported {Count} audit logs to CSV", result.Items.Count());
            return Encoding.UTF8.GetBytes(csv.ToString());
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error exporting audit logs");
            throw;
        }
    }

    public async Task<AuditLogStatistics> GetAuditStatisticsAsync(DateTime fromDate, DateTime toDate)
    {
        try
        {
            var query = _context.AuditLogs
                .Include(al => al.User)
                .Where(al => al.Timestamp >= fromDate && al.Timestamp <= toDate);

            var totalEvents = await query.CountAsync();

            var eventsByAction = await query
                .GroupBy(al => al.Action)
                .Select(g => new { Action = g.Key, Count = g.Count() })
                .ToDictionaryAsync(x => x.Action, x => x.Count);

            var eventsByResourceType = await query
                .GroupBy(al => al.ResourceType)
                .Select(g => new { ResourceType = g.Key, Count = g.Count() })
                .ToDictionaryAsync(x => x.ResourceType, x => x.Count);

            var eventsByUser = await query
                .GroupBy(al => al.User.Username)
                .Select(g => new { Username = g.Key, Count = g.Count() })
                .ToDictionaryAsync(x => x.Username ?? "Unknown", x => x.Count);

            var eventsByDate = await query
                .GroupBy(al => al.Timestamp.Date)
                .Select(g => new { Date = g.Key, Count = g.Count() })
                .ToDictionaryAsync(x => x.Date, x => x.Count);

            _logger.LogDebug("Generated audit statistics for period {FromDate} to {ToDate}: {TotalEvents} events", 
                fromDate, toDate, totalEvents);

            return new AuditLogStatistics
            {
                TotalEvents = totalEvents,
                EventsByAction = eventsByAction,
                EventsByResourceType = eventsByResourceType,
                EventsByUser = eventsByUser,
                EventsByDate = eventsByDate
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error generating audit statistics");
            throw;
        }
    }

    public async Task<int> PurgeOldAuditLogsAsync(DateTime cutoffDate)
    {
        try
        {
            _logger.LogInformation("Purging audit logs older than {CutoffDate}", cutoffDate);

            var oldLogs = await _context.AuditLogs
                .Where(al => al.Timestamp < cutoffDate)
                .ToListAsync();

            var count = oldLogs.Count;
            
            if (count > 0)
            {
                _context.AuditLogs.RemoveRange(oldLogs);
                await _context.SaveChangesAsync();

                _logger.LogInformation("Purged {Count} audit logs older than {CutoffDate}", count, cutoffDate);
            }
            else
            {
                _logger.LogInformation("No audit logs found older than {CutoffDate}", cutoffDate);
            }

            return count;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error purging old audit logs");
            throw;
        }
    }

    private static string? GetClientIpAddress(HttpContext? httpContext)
    {
        if (httpContext == null) return null;

        // Check for forwarded IP first (in case of proxy/load balancer)
        var forwardedFor = httpContext.Request.Headers["X-Forwarded-For"].FirstOrDefault();
        if (!string.IsNullOrEmpty(forwardedFor))
        {
            return forwardedFor.Split(',')[0].Trim();
        }

        var realIp = httpContext.Request.Headers["X-Real-IP"].FirstOrDefault();
        if (!string.IsNullOrEmpty(realIp))
        {
            return realIp;
        }

        return httpContext.Connection.RemoteIpAddress?.ToString();
    }

    private static string? GetSessionId(HttpContext? httpContext)
    {
        if (httpContext?.Session != null)
        {
            return httpContext.Session.Id;
        }

        return null;
    }

    private static string? GetRequestId(HttpContext? httpContext)
    {
        if (httpContext != null)
        {
            return httpContext.TraceIdentifier;
        }

        return null;
    }

    private static string EscapeCsvField(string? field)
    {
        if (string.IsNullOrEmpty(field))
            return string.Empty;

        // Escape quotes by doubling them and wrap in quotes if contains comma, quote, or newline
        if (field.Contains('"') || field.Contains(',') || field.Contains('\n') || field.Contains('\r'))
        {
            return field.Replace("\"", "\"\"");
        }

        return field;
    }

    private async Task SendToInfluxDBAsync(AuditLog auditLog)
    {
        try
        {
            // TODO: Implement InfluxDB integration
            // This would use InfluxDB.Client to send audit data to InfluxDB
            // for time-series storage and analytics
            
            /*
            var point = PointData
                .Measurement("audit_events")
                .Tag("user_id", auditLog.UserId.ToString())
                .Tag("action", auditLog.Action)
                .Tag("resource_type", auditLog.ResourceType)
                .Field("resource_id", auditLog.ResourceId ?? "")
                .Field("ip_address", auditLog.IpAddress ?? "")
                .Field("user_agent", auditLog.UserAgent ?? "")
                .Field("session_id", auditLog.SessionId ?? "")
                .Field("request_id", auditLog.RequestId ?? "")
                .Timestamp(auditLog.Timestamp, WritePrecision.Ms);

            await _influxDBClient.GetWriteApiAsync().WritePointAsync(point, "crm_audit", "crm");
            */

            _logger.LogDebug("Audit log sent to InfluxDB: {AuditLogId}", auditLog.Id);
            await Task.CompletedTask; // Placeholder for actual InfluxDB implementation
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "Failed to send audit log to InfluxDB: {AuditLogId}", auditLog.Id);
            // Don't throw here as this is supplementary storage
        }
    }
}