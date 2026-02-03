using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Application.DTOs;

public class UserPreferenceDto
{
    public Guid Id { get; set; }
    
    public Guid UserId { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(100)]
    public string PreferenceType { get; set; } = string.Empty;
    
    public Dictionary<string, object> PreferenceData { get; set; } = new();
    
    public DateTime CreatedAt { get; set; }
    
    public DateTime UpdatedAt { get; set; }
}

public class CreateUserPreferenceRequest
{
    public Guid UserId { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(100)]
    public string PreferenceType { get; set; } = string.Empty;
    
    public Dictionary<string, object> PreferenceData { get; set; } = new();
}

public class UpdateUserPreferenceRequest
{
    public Dictionary<string, object> PreferenceData { get; set; } = new();
}

public class ThemeDto
{
    public Guid Id { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string Name { get; set; } = string.Empty;
    
    [MaxLength(500)]
    public string? Description { get; set; }
    
    public Dictionary<string, object> ThemeSettings { get; set; } = new();
    
    public bool IsDefault { get; set; }
    
    public bool IsActive { get; set; }
    
    public DateTime CreatedAt { get; set; }
    
    public DateTime UpdatedAt { get; set; }
}