using UIConfigurationService.Application.DTOs;

namespace UIConfigurationService.Application.Services;

public interface IUILayoutService
{
    Task<UILayoutDto?> GetLayoutAsync(Guid id, CancellationToken cancellationToken = default);
    Task<UILayoutDto?> GetLayoutAsync(string objectType, string name, CancellationToken cancellationToken = default);
    Task<UILayoutDto?> GetDefaultLayoutAsync(string objectType, CancellationToken cancellationToken = default);
    Task<List<UILayoutDto>> GetLayoutsForObjectTypeAsync(string objectType, CancellationToken cancellationToken = default);
    Task<List<UILayoutDto>> GetLayoutsForRoleAsync(string objectType, string roleName, CancellationToken cancellationToken = default);
    Task<UILayoutDto> CreateLayoutAsync(CreateUILayoutRequest request, Guid createdBy, CancellationToken cancellationToken = default);
    Task<UILayoutDto> UpdateLayoutAsync(Guid id, CreateUILayoutRequest request, Guid updatedBy, CancellationToken cancellationToken = default);
    Task<bool> DeleteLayoutAsync(Guid id, CancellationToken cancellationToken = default);
    Task<UILayoutDto> SetDefaultLayoutAsync(Guid id, CancellationToken cancellationToken = default);
}