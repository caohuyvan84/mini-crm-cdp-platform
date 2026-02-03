using System.ComponentModel.DataAnnotations;

namespace UserManagementService.Domain.Entities;

/// <summary>
/// Represents a permission in the RBAC system
/// </summary>
public class Permission
{
    /// <summary>
    /// Unique identifier for the permission
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// The resource this permission applies to (e.g., "Contact", "Ticket", "System")
    /// </summary>
    [Required]
    [StringLength(100)]
    public string Resource { get; set; } = string.Empty;

    /// <summary>
    /// The action this permission allows (e.g., "Create", "Read", "Update", "Delete")
    /// </summary>
    [Required]
    [StringLength(50)]
    public string Action { get; set; } = string.Empty;

    /// <summary>
    /// Human-readable description of the permission
    /// </summary>
    [StringLength(500)]
    public string? Description { get; set; }

    /// <summary>
    /// Timestamp when the permission was created
    /// </summary>
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Navigation property for role permissions
    /// </summary>
    public virtual ICollection<RolePermission> RolePermissions { get; set; } = new List<RolePermission>();

    /// <summary>
    /// Gets all roles that have this permission
    /// </summary>
    public IEnumerable<Role> Roles => RolePermissions.Select(rp => rp.Role);

    /// <summary>
    /// Gets the full permission name in format "Resource:Action"
    /// </summary>
    public string FullName => $"{Resource}:{Action}";
}