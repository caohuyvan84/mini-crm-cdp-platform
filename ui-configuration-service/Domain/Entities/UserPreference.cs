using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Domain.Entities;

public class UserPreference
{
    public Guid Id { get; set; } = Guid.NewGuid();
    
    public Guid UserId { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(100)]
    public string PreferenceType { get; set; } = string.Empty; // "column_visibility", "sort_order", "filter_settings", etc.
    
    public Dictionary<string, object> PreferenceData { get; set; } = new();
    
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;
    
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;
}

public class Theme
{
    public Guid Id { get; set; } = Guid.NewGuid();
    
    [Required]
    [MaxLength(100)]
    public string Name { get; set; } = string.Empty;
    
    [MaxLength(500)]
    public string? Description { get; set; }
    
    public Dictionary<string, object> ThemeSettings { get; set; } = new();
    
    public bool IsDefault { get; set; }
    
    public bool IsActive { get; set; } = true;
    
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;
    
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;
}