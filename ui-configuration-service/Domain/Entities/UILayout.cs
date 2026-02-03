using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Domain.Entities;

public class UILayout
{
    public Guid Id { get; set; } = Guid.NewGuid();
    
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string Name { get; set; } = string.Empty;
    
    public bool IsDefault { get; set; }
    
    public List<LayoutSection> Sections { get; set; } = new();
    
    public List<string> ApplicableRoles { get; set; } = new();
    
    public int Version { get; set; } = 1;
    
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;
    
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;
    
    public Guid CreatedBy { get; set; }
    
    public Guid? UpdatedBy { get; set; }
}

public class LayoutSection
{
    public Guid Id { get; set; } = Guid.NewGuid();
    
    [Required]
    [MaxLength(200)]
    public string Title { get; set; } = string.Empty;
    
    public List<FieldLayout> Fields { get; set; } = new();
    
    public int DisplayOrder { get; set; }
    
    public bool Collapsible { get; set; }
    
    [MaxLength(100)]
    public string? CssClass { get; set; }
    
    public Guid UILayoutId { get; set; }
    
    public UILayout UILayout { get; set; } = null!;
}

public class FieldLayout
{
    public Guid Id { get; set; } = Guid.NewGuid();
    
    [Required]
    [MaxLength(100)]
    public string FieldName { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string DisplayName { get; set; } = string.Empty;
    
    public int Width { get; set; } = 12; // Bootstrap grid system (1-12)
    
    public bool Required { get; set; }
    
    public bool ReadOnly { get; set; }
    
    public int DisplayOrder { get; set; }
    
    [MaxLength(500)]
    public string? ValidationMessage { get; set; }
    
    public Dictionary<string, object> CustomProperties { get; set; } = new();
    
    public Guid LayoutSectionId { get; set; }
    
    public LayoutSection LayoutSection { get; set; } = null!;
}