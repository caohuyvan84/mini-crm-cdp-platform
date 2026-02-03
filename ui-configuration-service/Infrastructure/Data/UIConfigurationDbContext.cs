using Microsoft.EntityFrameworkCore;
using System.Text.Json;
using UIConfigurationService.Domain.Entities;

namespace UIConfigurationService.Infrastructure.Data;

public class UIConfigurationDbContext : DbContext
{
    public UIConfigurationDbContext(DbContextOptions<UIConfigurationDbContext> options) : base(options)
    {
    }

    public DbSet<UILayout> UILayouts { get; set; }
    public DbSet<LayoutSection> LayoutSections { get; set; }
    public DbSet<FieldLayout> FieldLayouts { get; set; }
    public DbSet<UserPreference> UserPreferences { get; set; }
    public DbSet<Theme> Themes { get; set; }

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        base.OnModelCreating(modelBuilder);

        // Configure UILayout
        modelBuilder.Entity<UILayout>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => new { e.ObjectType, e.Name }).IsUnique();
            entity.HasIndex(e => e.ObjectType);
            
            entity.Property(e => e.ApplicableRoles)
                .HasConversion(
                    v => JsonSerializer.Serialize(v, (JsonSerializerOptions?)null),
                    v => JsonSerializer.Deserialize<List<string>>(v, (JsonSerializerOptions?)null) ?? new List<string>());

            entity.HasMany(e => e.Sections)
                .WithOne(e => e.UILayout)
                .HasForeignKey(e => e.UILayoutId)
                .OnDelete(DeleteBehavior.Cascade);
        });

        // Configure LayoutSection
        modelBuilder.Entity<LayoutSection>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => new { e.UILayoutId, e.DisplayOrder });

            entity.HasMany(e => e.Fields)
                .WithOne(e => e.LayoutSection)
                .HasForeignKey(e => e.LayoutSectionId)
                .OnDelete(DeleteBehavior.Cascade);
        });

        // Configure FieldLayout
        modelBuilder.Entity<FieldLayout>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => new { e.LayoutSectionId, e.DisplayOrder });
            
            entity.Property(e => e.CustomProperties)
                .HasConversion(
                    v => JsonSerializer.Serialize(v, (JsonSerializerOptions?)null),
                    v => JsonSerializer.Deserialize<Dictionary<string, object>>(v, (JsonSerializerOptions?)null) ?? new Dictionary<string, object>());
        });

        // Configure UserPreference
        modelBuilder.Entity<UserPreference>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => new { e.UserId, e.ObjectType, e.PreferenceType }).IsUnique();
            entity.HasIndex(e => e.UserId);
            
            entity.Property(e => e.PreferenceData)
                .HasConversion(
                    v => JsonSerializer.Serialize(v, (JsonSerializerOptions?)null),
                    v => JsonSerializer.Deserialize<Dictionary<string, object>>(v, (JsonSerializerOptions?)null) ?? new Dictionary<string, object>());
        });

        // Configure Theme
        modelBuilder.Entity<Theme>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.HasIndex(e => e.Name).IsUnique();
            
            entity.Property(e => e.ThemeSettings)
                .HasConversion(
                    v => JsonSerializer.Serialize(v, (JsonSerializerOptions?)null),
                    v => JsonSerializer.Deserialize<Dictionary<string, object>>(v, (JsonSerializerOptions?)null) ?? new Dictionary<string, object>());
        });
    }
}