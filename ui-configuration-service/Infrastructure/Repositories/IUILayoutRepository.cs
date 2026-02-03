using UIConfigurationService.Domain.Entities;

namespace UIConfigurationService.Infrastructure.Repositories;

public interface IUILayoutRepository
{
    Task<UILayout?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default);
    Task<UILayout?> GetByObjectTypeAndNameAsync(string objectType, string name, CancellationToken cancellationToken = default);
    Task<UILayout?> GetDefaultLayoutAsync(string objectType, CancellationToken cancellationToken = default);
    Task<List<UILayout>> GetLayoutsForObjectTypeAsync(string objectType, CancellationToken cancellationToken = default);
    Task<List<UILayout>> GetLayoutsForRoleAsync(string objectType, string roleName, CancellationToken cancellationToken = default);
    Task<UILayout> CreateAsync(UILayout layout, CancellationToken cancellationToken = default);
    Task<UILayout> UpdateAsync(UILayout layout, CancellationToken cancellationToken = default);
    Task<bool> DeleteAsync(Guid id, CancellationToken cancellationToken = default);
    Task<bool> ExistsAsync(string objectType, string name, Guid? excludeId = null, CancellationToken cancellationToken = default);
}