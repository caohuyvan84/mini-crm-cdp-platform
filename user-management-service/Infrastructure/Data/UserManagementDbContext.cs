using Microsoft.EntityFrameworkCore;
using UserManagementService.Domain.Entities;
using System.Text.Json;

namespace UserManagementService.Infrastructure.Data;

/// <summary>
/// Entity Framework DbContext for User Management Service
/// </summary>
public class UserManagementDbContext : DbContext
{
    public UserManagementDbContext(DbContextOptions<UserManagementDbContext> options) : base(options)
    {
    }

    /// <summary>
    /// Users table
    /// </summary>
    public DbSet<User> Users { get; set; } = null!;

    /// <summary>
    /// Roles table
    /// </summary>
    public DbSet<Role> Roles { get; set; } = null!;

    /// <summary>
    /// Permissions table
    /// </summary>
    public DbSet<Permission> Permissions { get; set; } = null!;

    /// <summary>
    /// User-Role junction table
    /// </summary>
    public DbSet<UserRole> UserRoles { get; set; } = null!;

    /// <summary>
    /// Role-Permission junction table
    /// </summary>
    public DbSet<RolePermission> RolePermissions { get; set; } = null!;

    /// <summary>
    /// Audit logs table
    /// </summary>
    public DbSet<AuditLog> AuditLogs { get; set; } = null!;

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        base.OnModelCreating(modelBuilder);

        // Configure User entity
        modelBuilder.Entity<User>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => e.Username).IsUnique();
            entity.HasIndex(e => e.Email).IsUnique();
            entity.HasIndex(e => e.KeycloakId).IsUnique();
            
            // Configure JSON serialization for ExternalProviderIds
            entity.Property(e => e.ExternalProviderIds)
                .HasConversion(
                    v => JsonSerializer.Serialize(v, (JsonSerializerOptions?)null),
                    v => JsonSerializer.Deserialize<Dictionary<string, string>>(v, (JsonSerializerOptions?)null) ?? new Dictionary<string, string>()
                );

            entity.Property(e => e.CreatedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
            entity.Property(e => e.UpdatedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Configure Role entity
        modelBuilder.Entity<Role>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => e.Name).IsUnique();
            entity.HasIndex(e => e.KeycloakRoleId).IsUnique();
            
            entity.Property(e => e.CreatedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
            entity.Property(e => e.UpdatedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Configure Permission entity
        modelBuilder.Entity<Permission>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => new { e.Resource, e.Action }).IsUnique();
            
            entity.Property(e => e.CreatedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Configure UserRole junction entity
        modelBuilder.Entity<UserRole>(entity =>
        {
            entity.HasKey(e => new { e.UserId, e.RoleId });
            
            entity.HasOne(e => e.User)
                .WithMany(u => u.UserRoles)
                .HasForeignKey(e => e.UserId)
                .OnDelete(DeleteBehavior.Cascade);
                
            entity.HasOne(e => e.Role)
                .WithMany(r => r.UserRoles)
                .HasForeignKey(e => e.RoleId)
                .OnDelete(DeleteBehavior.Cascade);
                
            entity.Property(e => e.AssignedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Configure RolePermission junction entity
        modelBuilder.Entity<RolePermission>(entity =>
        {
            entity.HasKey(e => new { e.RoleId, e.PermissionId });
            
            entity.HasOne(e => e.Role)
                .WithMany(r => r.RolePermissions)
                .HasForeignKey(e => e.RoleId)
                .OnDelete(DeleteBehavior.Cascade);
                
            entity.HasOne(e => e.Permission)
                .WithMany(p => p.RolePermissions)
                .HasForeignKey(e => e.PermissionId)
                .OnDelete(DeleteBehavior.Cascade);
                
            entity.Property(e => e.GrantedAt).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Configure AuditLog entity
        modelBuilder.Entity<AuditLog>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => e.UserId);
            entity.HasIndex(e => e.ResourceType);
            entity.HasIndex(e => e.ResourceId);
            entity.HasIndex(e => e.Timestamp);
            entity.HasIndex(e => e.RequestId);
            
            entity.HasOne(e => e.User)
                .WithMany(u => u.AuditLogs)
                .HasForeignKey(e => e.UserId)
                .OnDelete(DeleteBehavior.Restrict); // Don't delete audit logs when user is deleted
                
            entity.Property(e => e.Timestamp).HasDefaultValueSql("CURRENT_TIMESTAMP");
        });

        // Seed default data
        SeedDefaultData(modelBuilder);
    }

    private static void SeedDefaultData(ModelBuilder modelBuilder)
    {
        // Seed default permissions
        var permissions = new[]
        {
            new Permission { Id = Guid.NewGuid(), Resource = "User", Action = "Create", Description = "Create new users" },
            new Permission { Id = Guid.NewGuid(), Resource = "User", Action = "Read", Description = "View user information" },
            new Permission { Id = Guid.NewGuid(), Resource = "User", Action = "Update", Description = "Update user information" },
            new Permission { Id = Guid.NewGuid(), Resource = "User", Action = "Delete", Description = "Delete users" },
            new Permission { Id = Guid.NewGuid(), Resource = "Role", Action = "Create", Description = "Create new roles" },
            new Permission { Id = Guid.NewGuid(), Resource = "Role", Action = "Read", Description = "View role information" },
            new Permission { Id = Guid.NewGuid(), Resource = "Role", Action = "Update", Description = "Update role information" },
            new Permission { Id = Guid.NewGuid(), Resource = "Role", Action = "Delete", Description = "Delete roles" },
            new Permission { Id = Guid.NewGuid(), Resource = "Permission", Action = "Read", Description = "View permissions" },
            new Permission { Id = Guid.NewGuid(), Resource = "Permission", Action = "Assign", Description = "Assign permissions to roles" },
            new Permission { Id = Guid.NewGuid(), Resource = "Object", Action = "Create", Description = "Create object instances" },
            new Permission { Id = Guid.NewGuid(), Resource = "Object", Action = "Read", Description = "View object instances" },
            new Permission { Id = Guid.NewGuid(), Resource = "Object", Action = "Update", Description = "Update object instances" },
            new Permission { Id = Guid.NewGuid(), Resource = "Object", Action = "Delete", Description = "Delete object instances" },
            new Permission { Id = Guid.NewGuid(), Resource = "System", Action = "Admin", Description = "System administration access" }
        };

        modelBuilder.Entity<Permission>().HasData(permissions);

        // Seed default roles
        var adminRoleId = Guid.NewGuid();
        var userRoleId = Guid.NewGuid();
        var managerRoleId = Guid.NewGuid();

        var roles = new[]
        {
            new Role { Id = adminRoleId, Name = "Administrator", DisplayName = "System Administrator", Description = "Full system access" },
            new Role { Id = userRoleId, Name = "User", DisplayName = "Standard User", Description = "Basic user access" },
            new Role { Id = managerRoleId, Name = "Manager", DisplayName = "Manager", Description = "Management level access" }
        };

        modelBuilder.Entity<Role>().HasData(roles);

        // Seed role permissions
        var rolePermissions = new List<RolePermission>();

        // Administrator gets all permissions
        foreach (var permission in permissions)
        {
            rolePermissions.Add(new RolePermission { RoleId = adminRoleId, PermissionId = permission.Id });
        }

        // User gets basic read permissions
        var userPermissions = permissions.Where(p => p.Action == "Read" && (p.Resource == "User" || p.Resource == "Object")).ToArray();
        foreach (var permission in userPermissions)
        {
            rolePermissions.Add(new RolePermission { RoleId = userRoleId, PermissionId = permission.Id });
        }

        // Manager gets user and object management permissions
        var managerPermissions = permissions.Where(p => p.Resource == "User" || p.Resource == "Object").ToArray();
        foreach (var permission in managerPermissions)
        {
            rolePermissions.Add(new RolePermission { RoleId = managerRoleId, PermissionId = permission.Id });
        }

        modelBuilder.Entity<RolePermission>().HasData(rolePermissions);
    }

    public override async Task<int> SaveChangesAsync(CancellationToken cancellationToken = default)
    {
        // Update timestamps for modified entities
        var entries = ChangeTracker.Entries()
            .Where(e => e.State == EntityState.Modified)
            .Select(e => e.Entity);

        foreach (var entity in entries)
        {
            if (entity is User user)
                user.UpdatedAt = DateTime.UtcNow;
            else if (entity is Role role)
                role.UpdatedAt = DateTime.UtcNow;
        }

        return await base.SaveChangesAsync(cancellationToken);
    }
}