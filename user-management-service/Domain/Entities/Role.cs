using System.ComponentModel.DataAnnotations;

namespace UserManagementService.Domain.Entities;

/// <summary>
/// Represents a role in the RBAC system
/// </summary>
public class Role
{
    /// <summary>
    /// Unique identifier for the role
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// Unique name of the role
    /// </summary>
    [Required]
    [StringLength(100)]
    public string Name { get; set; } = string.Empty;

    /// <summary>
    /// Human-readable display name for the role
    /// </summary>
    [StringLength(200)]
    public string? DisplayName { get; set; }

    /// <summary>
    /// Description of the role's purpose and responsibilities
    /// </summary>
    [StringLength(500)]
    public string? Description { get; set; }

    /// <summary>
    /// Indicates if the role is active and can be assigned
    /// </summary>
    public bool IsActive { get; set; } = true;

    /// <summary>
    /// Timestamp when the role was created
    /// </summary>
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Timestamp when the role was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Keycloak role ID for external identity management
    /// </summary>
    [StringLength(255)]
    public string? KeycloakRoleId { get; set; }

    /// <summary>
    /// Navigation property for user roles
    /// </summary>
    public virtual ICollection<UserRole> UserRoles { get; set; } = new List<UserRole>();

    /// <summary>
    /// Navigation property for role permissions
    /// </summary>
    public virtual ICollection<RolePermission> RolePermissions { get; set; } = new List<RolePermission>();

    /// <summary>
    /// Gets all users assigned to this role
    /// </summary>
    public IEnumerable<User> Users => UserRoles.Select(ur => ur.User);

    /// <summary>
    /// Gets all permissions granted by this role
    /// </summary>
    public IEnumerable<Permission> Permissions => RolePermissions.Select(rp => rp.Permission);
}