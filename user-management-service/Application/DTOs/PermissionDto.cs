namespace UserManagementService.Application.DTOs;

/// <summary>
/// Data transfer object for Permission entity
/// </summary>
public class PermissionDto
{
    public Guid Id { get; set; }
    public string Resource { get; set; } = string.Empty;
    public string Action { get; set; } = string.Empty;
    public string FullName { get; set; } = string.Empty;
    public string? Description { get; set; }
    public DateTime CreatedAt { get; set; }
}

/// <summary>
/// Request model for creating a new permission
/// </summary>
public class CreatePermissionRequest
{
    public string Resource { get; set; } = string.Empty;
    public string Action { get; set; } = string.Empty;
    public string? Description { get; set; }
}

/// <summary>
/// Request model for updating a permission
/// </summary>
public class UpdatePermissionRequest
{
    public string? Resource { get; set; }
    public string? Action { get; set; }
    public string? Description { get; set; }
}