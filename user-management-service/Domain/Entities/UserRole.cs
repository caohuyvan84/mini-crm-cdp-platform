using System.ComponentModel.DataAnnotations;

namespace UserManagementService.Domain.Entities;

/// <summary>
/// Junction entity for many-to-many relationship between Users and Roles
/// </summary>
public class UserRole
{
    /// <summary>
    /// Foreign key to the User
    /// </summary>
    [Required]
    public Guid UserId { get; set; }

    /// <summary>
    /// Navigation property to the User
    /// </summary>
    public virtual User User { get; set; } = null!;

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
    /// Timestamp when the role was assigned to the user
    /// </summary>
    public DateTime AssignedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// User who assigned this role
    /// </summary>
    public Guid? AssignedBy { get; set; }
}