using System.ComponentModel.DataAnnotations;

namespace UIConfigurationService.Application.DTOs;

public class UILayoutDto
{
    public Guid Id { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string Name { get; set; } = string.Empty;
    
    public bool IsDefault { get; set; }
    
    public List<LayoutSectionDto> Sections { get; set; } = new();
    
    public List<string> ApplicableRoles { get; set; } = new();
    
    public int Version { get; set; }
    
    public DateTime CreatedAt { get; set; }
    
    public DateTime UpdatedAt { get; set; }
    
    public Guid CreatedBy { get; set; }
    
    public Guid? UpdatedBy { get; set; }
}

public class LayoutSectionDto
{
    public Guid Id { get; set; }
    
    [Required]
    [MaxLength(200)]
    public string Title { get; set; } = string.Empty;
    
    public List<FieldLayoutDto> Fields { get; set; } = new();
    
    public int DisplayOrder { get; set; }
    
    public bool Collapsible { get; set; }
    
    [MaxLength(100)]
    public string? CssClass { get; set; }
}

public class FieldLayoutDto
{
    public Guid Id { get; set; }
    
    [Required]
    [MaxLength(100)]
    public string FieldName { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string DisplayName { get; set; } = string.Empty;
    
    [Range(1, 12)]
    public int Width { get; set; } = 12;
    
    public bool Required { get; set; }
    
    public bool ReadOnly { get; set; }
    
    public int DisplayOrder { get; set; }
    
    [MaxLength(500)]
    public string? ValidationMessage { get; set; }
    
    public Dictionary<string, object> CustomProperties { get; set; } = new();
}

public class CreateUILayoutRequest
{
    [Required]
    [MaxLength(100)]
    public string ObjectType { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string Name { get; set; } = string.Empty;
    
    public bool IsDefault { get; set; }
    
    public List<CreateLayoutSectionRequest> Sections { get; set; } = new();
    
    public List<string> ApplicableRoles { get; set; } = new();
}

public class CreateLayoutSectionRequest
{
    [Required]
    [MaxLength(200)]
    public string Title { get; set; } = string.Empty;
    
    public List<CreateFieldLayoutRequest> Fields { get; set; } = new();
    
    public int DisplayOrder { get; set; }
    
    public bool Collapsible { get; set; }
    
    [MaxLength(100)]
    public string? CssClass { get; set; }
}

public class CreateFieldLayoutRequest
{
    [Required]
    [MaxLength(100)]
    public string FieldName { get; set; } = string.Empty;
    
    [Required]
    [MaxLength(200)]
    public string DisplayName { get; set; } = string.Empty;
    
    [Range(1, 12)]
    public int Width { get; set; } = 12;
    
    public bool Required { get; set; }
    
    public bool ReadOnly { get; set; }
    
    public int DisplayOrder { get; set; }
    
    [MaxLength(500)]
    public string? ValidationMessage { get; set; }
    
    public Dictionary<string, object> CustomProperties { get; set; } = new();
}