using Microsoft.EntityFrameworkCore;
using UIConfigurationService.Domain.Entities;
using UIConfigurationService.Infrastructure.Data;

namespace UIConfigurationService.Infrastructure.Repositories;

public class UserPreferenceRepository : IUserPreferenceRepository
{
    private readonly UIConfigurationDbContext _context;

    public UserPreferenceRepository(UIConfigurationDbContext context)
    {
        _context = context;
    }

    public async Task<UserPreference?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default)
    {
        return await _context.UserPreferences.FindAsync(new object[] { id }, cancellationToken);
    }

    public async Task<UserPreference?> GetUserPreferenceAsync(Guid userId, string objectType, string preferenceType, CancellationToken cancellationToken = default)
    {
        return await _context.UserPreferences
            .FirstOrDefaultAsync(p => p.UserId == userId && 
                                     p.ObjectType == objectType && 
                                     p.PreferenceType == preferenceType, cancellationToken);
    }

    public async Task<List<UserPreference>> GetUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default)
    {
        var query = _context.UserPreferences.Where(p => p.UserId == userId);
        
        if (!string.IsNullOrEmpty(objectType))
        {
            query = query.Where(p => p.ObjectType == objectType);
        }
        
        return await query.OrderBy(p => p.ObjectType).ThenBy(p => p.PreferenceType).ToListAsync(cancellationToken);
    }

    public async Task<UserPreference> CreateOrUpdateAsync(UserPreference preference, CancellationToken cancellationToken = default)
    {
        var existing = await GetUserPreferenceAsync(preference.UserId, preference.ObjectType, preference.PreferenceType, cancellationToken);
        
        if (existing != null)
        {
            existing.PreferenceData = preference.PreferenceData;
            existing.UpdatedAt = DateTime.UtcNow;
            _context.UserPreferences.Update(existing);
            await _context.SaveChangesAsync(cancellationToken);
            return existing;
        }
        else
        {
            preference.CreatedAt = DateTime.UtcNow;
            preference.UpdatedAt = DateTime.UtcNow;
            _context.UserPreferences.Add(preference);
            await _context.SaveChangesAsync(cancellationToken);
            return preference;
        }
    }

    public async Task<bool> DeleteAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var preference = await _context.UserPreferences.FindAsync(new object[] { id }, cancellationToken);
        if (preference == null)
            return false;

        _context.UserPreferences.Remove(preference);
        await _context.SaveChangesAsync(cancellationToken);
        return true;
    }

    public async Task<bool> DeleteUserPreferencesAsync(Guid userId, string? objectType = null, CancellationToken cancellationToken = default)
    {
        var query = _context.UserPreferences.Where(p => p.UserId == userId);
        
        if (!string.IsNullOrEmpty(objectType))
        {
            query = query.Where(p => p.ObjectType == objectType);
        }
        
        var preferences = await query.ToListAsync(cancellationToken);
        if (!preferences.Any())
            return false;

        _context.UserPreferences.RemoveRange(preferences);
        await _context.SaveChangesAsync(cancellationToken);
        return true;
    }
}