using AutoMapper;
using UIConfigurationService.Application.DTOs;
using UIConfigurationService.Domain.Entities;
using UIConfigurationService.Infrastructure.Repositories;
using UIConfigurationService.Infrastructure.Caching;

namespace UIConfigurationService.Application.Services;

public class UserPreferenceService : IUserPreferenceService
{
    private readonly IUserPreferenceRepository _preferenceRepository;
    private readonly ICacheService _cacheService;
    private readonly IMapper _mapper;
    private readonly ILogger<UserPreferenceService> _logger;

    public UserPreferenceService(
        IUserPreferenceRepository preferenceRepository,
        ICacheService cacheService,
        IMapper mapper,
        ILogger<UserPreferenceService> logger)
    {
        _preferenceRepository = preferenceRepository;
        _cacheService = cacheService;
        _mapper = mapper;
        _logger = logger;
    }

    public async Task<UserPreferenceDto?> GetUserPreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"preference:{userId}:{objectType}:{preferenceType}";
        var cachedPreference = await _cacheService.GetAsync<UserPreferenceDto>(cacheKey, cancellationToken);
        
        if (cachedPreference != null)
        {
            return cachedPreference;
        }

        var preference = await _preferenceRepository.GetUserPreferenceAsync(userId, objectType, preferenceType, cancellationToken);
        if (preference == null)
            return null;

        var preferenceDto = _mapper.Map<UserPreferenceDto>(preference);
        await _cacheService.SetAsync(cacheKey, preferenceDto, TimeSpan.FromHours(2), cancellationToken);
        
        return preferenceDto;
    }

    public async Task<List<UserPreferenceDto>> GetUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default)
    {
        var cacheKey = string.IsNullOrEmpty(objectType) 
            ? $"preferences:user:{userId}" 
            : $"preferences:user:{userId}:objectType:{objectType}";
            
        var cachedPreferences = await _cacheService.GetAsync<List<UserPreferenceDto>>(cacheKey, cancellationToken);
        
        if (cachedPreferences != null)
        {
            return cachedPreferences;
        }

        var preferences = await _preferenceRepository.GetUserPreferencesAsync(userId, objectType, cancellationToken);
        var preferenceDtos = _mapper.Map<List<UserPreferenceDto>>(preferences);
        
        await _cacheService.SetAsync(cacheKey, preferenceDtos, TimeSpan.FromHours(1), cancellationToken);
        
        return preferenceDtos;
    }

    public async Task<UserPreferenceDto> CreateOrUpdatePreferenceAsync(CreateUserPreferenceRequest request, CancellationToken cancellationToken = default)
    {
        var preference = _mapper.Map<UserPreference>(request);
        var savedPreference = await _preferenceRepository.CreateOrUpdateAsync(preference, cancellationToken);
        var preferenceDto = _mapper.Map<UserPreferenceDto>(savedPreference);

        // Invalidate cache
        await InvalidateUserPreferenceCaches(request.UserId, request.ObjectType, cancellationToken);

        _logger.LogInformation("Created/Updated preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
            request.PreferenceType, request.UserId, request.ObjectType);
        
        return preferenceDto;
    }

    public async Task<UserPreferenceDto> UpdatePreferenceAsync(Guid userId, string objectType, string preferenceType, UpdateUserPreferenceRequest request, CancellationToken cancellationToken = default)
    {
        var existingPreference = await _preferenceRepository.GetUserPreferenceAsync(userId, objectType, preferenceType, cancellationToken);
        
        if (existingPreference == null)
        {
            // Create new preference if it doesn't exist
            var createRequest = new CreateUserPreferenceRequest
            {
                UserId = userId,
                ObjectType = objectType,
                PreferenceType = preferenceType,
                PreferenceData = request.PreferenceData
            };
            
            return await CreateOrUpdatePreferenceAsync(createRequest, cancellationToken);
        }

        existingPreference.PreferenceData = request.PreferenceData;
        existingPreference.UpdatedAt = DateTime.UtcNow;

        var savedPreference = await _preferenceRepository.CreateOrUpdateAsync(existingPreference, cancellationToken);
        var preferenceDto = _mapper.Map<UserPreferenceDto>(savedPreference);

        // Invalidate cache
        await InvalidateUserPreferenceCaches(userId, objectType, cancellationToken);

        _logger.LogInformation("Updated preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
            preferenceType, userId, objectType);
        
        return preferenceDto;
    }

    public async Task<bool> DeletePreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default)
    {
        var preference = await _preferenceRepository.GetUserPreferenceAsync(userId, objectType, preferenceType, cancellationToken);
        if (preference == null)
            return false;

        var deleted = await _preferenceRepository.DeleteAsync(preference.Id, cancellationToken);
        
        if (deleted)
        {
            // Invalidate cache
            await InvalidateUserPreferenceCaches(userId, objectType, cancellationToken);
            
            _logger.LogInformation("Deleted preference {PreferenceType} for user {UserId} and object type {ObjectType}", 
                preferenceType, userId, objectType);
        }

        return deleted;
    }

    public async Task<bool> DeleteAllUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default)
    {
        var deleted = await _preferenceRepository.DeleteUserPreferencesAsync(userId, objectType, cancellationToken);
        
        if (deleted)
        {
            // Invalidate cache
            await InvalidateUserPreferenceCaches(userId, objectType ?? string.Empty, cancellationToken);
            
            _logger.LogInformation("Deleted all preferences for user {UserId} and object type {ObjectType}", 
                userId, objectType ?? "all");
        }

        return deleted;
    }

    public async Task<Dictionary<string, object>> GetColumnPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default)
    {
        var preference = await GetUserPreferenceAsync(userId, objectType, "column_visibility", cancellationToken);
        return preference?.PreferenceData ?? GetDefaultColumnPreferences();
    }

    public async Task<Dictionary<string, object>> GetSortPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default)
    {
        var preference = await GetUserPreferenceAsync(userId, objectType, "sort_order", cancellationToken);
        return preference?.PreferenceData ?? GetDefaultSortPreferences();
    }

    public async Task<Dictionary<string, object>> GetFilterPreferencesAsync(Guid userId, string objectType, CancellationToken cancellationToken = default)
    {
        var preference = await GetUserPreferenceAsync(userId, objectType, "filter_settings", cancellationToken);
        return preference?.PreferenceData ?? GetDefaultFilterPreferences();
    }

    public async Task SynchronizePreferencesAsync(Guid userId, CancellationToken cancellationToken = default)
    {
        // This method would typically sync preferences across multiple sessions/devices
        // For now, we'll just refresh the cache
        
        var preferences = await _preferenceRepository.GetUserPreferencesAsync(userId, cancellationToken: cancellationToken);
        
        // Group by object type and cache
        var groupedPreferences = preferences.GroupBy(p => p.ObjectType);
        
        foreach (var group in groupedPreferences)
        {
            var objectType = group.Key;
            var objectPreferences = _mapper.Map<List<UserPreferenceDto>>(group.ToList());
            
            var cacheKey = $"preferences:user:{userId}:objectType:{objectType}";
            await _cacheService.SetAsync(cacheKey, objectPreferences, TimeSpan.FromHours(1), cancellationToken);
        }

        // Cache all preferences
        var allPreferences = _mapper.Map<List<UserPreferenceDto>>(preferences);
        var allCacheKey = $"preferences:user:{userId}";
        await _cacheService.SetAsync(allCacheKey, allPreferences, TimeSpan.FromHours(1), cancellationToken);

        _logger.LogInformation("Synchronized preferences for user {UserId}", userId);
    }

    private async Task InvalidateUserPreferenceCaches(Guid userId, string objectType, CancellationToken cancellationToken)
    {
        await _cacheService.RemoveAsync($"preferences:user:{userId}", cancellationToken);
        await _cacheService.RemoveAsync($"preferences:user:{userId}:objectType:{objectType}", cancellationToken);
        await _cacheService.RemoveByPatternAsync($"preference:{userId}:{objectType}:*", cancellationToken);
    }

    private static Dictionary<string, object> GetDefaultColumnPreferences()
    {
        return new Dictionary<string, object>
        {
            { "visibleColumns", new List<string> { "id", "name", "created_at", "updated_at" } },
            { "columnOrder", new List<string> { "id", "name", "created_at", "updated_at" } },
            { "columnWidths", new Dictionary<string, int> { { "id", 100 }, { "name", 200 }, { "created_at", 150 }, { "updated_at", 150 } } }
        };
    }

    private static Dictionary<string, object> GetDefaultSortPreferences()
    {
        return new Dictionary<string, object>
        {
            { "sortField", "created_at" },
            { "sortDirection", "desc" }
        };
    }

    private static Dictionary<string, object> GetDefaultFilterPreferences()
    {
        return new Dictionary<string, object>
        {
            { "activeFilters", new List<object>() },
            { "savedFilters", new List<object>() }
        };
    }
}