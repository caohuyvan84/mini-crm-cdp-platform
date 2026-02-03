using System.ComponentModel.DataAnnotations;

namespace UserManagementService.Domain.Entities;

/// <summary>
/// Represents an audit log entry for tracking system activities
/// </summary>
public class AuditLog
{
    /// <summary>
    /// Unique identifier for the audit log entry
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// User who performed the action
    /// </summary>
    [Required]
    public Guid UserId { get; set; }

    /// <summary>
    /// Navigation property to the User
    /// </summary>
    public virtual User User { get; set; } = null!;

    /// <summary>
    /// The action that was performed (e.g., "Create", "Update", "Delete")
    /// </summary>
    [Required]
    [StringLength(100)]
    public string Action { get; set; } = string.Empty;

    /// <summary>
    /// The type of resource that was affected (e.g., "User", "Role", "Permission")
    /// </summary>
    [Required]
    [StringLength(100)]
    public string ResourceType { get; set; } = string.Empty;

    /// <summary>
    /// The ID of the specific resource that was affected
    /// </summary>
    [StringLength(255)]
    public string? ResourceId { get; set; }

    /// <summary>
    /// IP address of the user who performed the action
    /// </summary>
    [StringLength(45)] // IPv6 max length
    public string? IpAddress { get; set; }

    /// <summary>
    /// User agent string from the request
    /// </summary>
    [StringLength(500)]
    public string? UserAgent { get; set; }

    /// <summary>
    /// Previous values before the change (JSON format)
    /// </summary>
    public string? OldValues { get; set; }

    /// <summary>
    /// New values after the change (JSON format)
    /// </summary>
    public string? NewValues { get; set; }

    /// <summary>
    /// Session ID for tracking user sessions
    /// </summary>
    [StringLength(255)]
    public string? SessionId { get; set; }

    /// <summary>
    /// Request ID for correlation across services
    /// </summary>
    [StringLength(255)]
    public string? RequestId { get; set; }

    /// <summary>
    /// Timestamp when the action was performed
    /// </summary>
    public DateTime Timestamp { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Additional metadata about the action (JSON format)
    /// </summary>
    public string? Metadata { get; set; }
}