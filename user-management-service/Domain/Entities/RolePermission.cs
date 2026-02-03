using System.ComponentModel.DataAnnotations;

namespace UserManagementService.Domain.Entities;

/// <summary>
/// Junction entity for many-to-many relationship between Roles and Permissions
/// </summary>
public class RolePermission
{
    /// <summary>
    /// Foreign key to the Role
    /// </summary>
    [Required]
    public Guid RoleId { get; set; }

    /// <summary>
    /// Navigation property to the Role
    /// </summary>
    public virtual Role Role { get; set; } = null!;

    /// <summary>
    /// Foreign key to the Permission
    /// </summary>
    [Required]
    public Guid PermissionId { get; set; }

    /// <summary>
    /// Navigation property to the Permission
    /// </summary>
    public virtual Permission Permission { get; set; } = null!;

    /// <summary>
    /// Timestamp when the permission was granted to the role
    /// </summary>
    public DateTime GrantedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// User who granted this permission
    /// </summary>
    public Guid? GrantedBy { get; set; }
}