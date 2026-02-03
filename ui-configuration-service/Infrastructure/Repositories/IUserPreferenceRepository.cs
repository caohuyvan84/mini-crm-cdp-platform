using UIConfigurationService.Domain.Entities;

namespace UIConfigurationService.Infrastructure.Repositories;

public interface IUserPreferenceRepository
{
    Task<UserPreference?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default);
    Task<UserPreference?> GetUserPreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default);
    Task<List<UserPreference>> GetUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default);
    Task<UserPreference> CreateOrUpdateAsync(UserPreference preference, CancellationToken cancellationToken = default);
    Task<bool> DeleteAsync(Guid id, CancellationToken cancellationToken = default);
    Task<bool> DeleteUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default);
}