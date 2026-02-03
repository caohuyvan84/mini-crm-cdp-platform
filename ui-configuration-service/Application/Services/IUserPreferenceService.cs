using UIConfigurationService.Application.DTOs;

namespace UIConfigurationService.Application.Services;

public interface IUserPreferenceService
{
    Task<UserPreferenceDto?> GetUserPreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default);
    Task<List<UserPreferenceDto>> GetUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default);
    Task<UserPreferenceDto> CreateOrUpdatePreferenceAsync(CreateUserPreferenceRequest request, CancellationToken cancellationToken = default);
    Task<UserPreferenceDto> UpdatePreferenceAsync(Guid userId, string objectType, string preferenceType, UpdateUserPreferenceRequest request, CancellationToken cancellationToken = default);
    Task<bool> DeletePreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default);
    Task<bool> DeleteAllUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default);
    Task<Dictionary<string, object>> GetColumnPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default);
    Task<Dictionary<string, object>> GetSortPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default);
    Task<Dictionary<string, object>> GetFilterPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default);
    Task SynchronizePreferencesAsync(Guid userId, CancellationToken cancellationToken = default);
}