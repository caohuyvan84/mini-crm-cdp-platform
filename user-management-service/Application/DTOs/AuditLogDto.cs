namespace UserManagementService.Application.DTOs;

/// <summary>
/// Data transfer object for AuditLog entity
/// </summary>
public class AuditLogDto
{
    public Guid Id { get; set; }
    public Guid UserId { get; set; }
    public string Username { get; set; } = string.Empty;
    public string Action { get; set; } = string.Empty;
    public string ResourceType { get; set; } = string.Empty;
    public string? ResourceId { get; set; }
    public string? IpAddress { get; set; }
    public string? UserAgent { get; set; }
    public string? OldValues { get; set; }
    public string? NewValues { get; set; }
    public string? SessionId { get; set; }
    public string? RequestId { get; set; }
    public DateTime Timestamp { get; set; }
    public string? Metadata { get; set; }
}

/// <summary>
/// Request model for creating an audit log entry
/// </summary>
public class AuditLogRequest
{
    public Guid UserId { get; set; }
    public string Action { get; set; } = string.Empty;
    public string ResourceType { get; set; } = string.Empty;
    public string? ResourceId { get; set; }
    public string? IpAddress { get; set; }
    public string? UserAgent { get; set; }
    public object? OldValues { get; set; }
    public object? NewValues { get; set; }
    public string? SessionId { get; set; }
    public string? RequestId { get; set; }
    public Dictionary<string, object>? Metadata { get; set; }
}

/// <summary>
/// Filter model for audit log queries
/// </summary>
public class AuditLogFilter
{
    public Guid? UserId { get; set; }
    public string? Action { get; set; }
    public string? ResourceType { get; set; }
    public string? ResourceId { get; set; }
    public DateTime? FromDate { get; set; }
    public DateTime? ToDate { get; set; }
    public string? IpAddress { get; set; }
    public string? SearchTerm { get; set; }
    public int Page { get; set; } = 1;
    public int PageSize { get; set; } = 10;
    public string? SortBy { get; set; } = "Timestamp";
    public bool SortDescending { get; set; } = true;
}

/// <summary>
/// Audit log statistics
/// </summary>
public class AuditLogStatistics
{
    public int TotalEvents { get; set; }
    public Dictionary<string, int> EventsByAction { get; set; } = new();
    public Dictionary<string, int> EventsByResourceType { get; set; } = new();
    public Dictionary<string, int> EventsByUser { get; set; } = new();
    public Dictionary<DateTime, int> EventsByDate { get; set; } = new();
}