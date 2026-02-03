using Microsoft.EntityFrameworkCore;
using UIConfigurationService.Domain.Entities;
using UIConfigurationService.Infrastructure.Data;

namespace UIConfigurationService.Infrastructure.Repositories;

public class UILayoutRepository : IUILayoutRepository
{
    private readonly UIConfigurationDbContext _context;

    public UILayoutRepository(UIConfigurationDbContext context)
    {
        _context = context;
    }

    public async Task<UILayout?> GetByIdAsync(Guid id, CancellationToken cancellationToken = default)
    {
        return await _context.UILayouts
            .Include(l => l.Sections.OrderBy(s => s.DisplayOrder))
                .ThenInclude(s => s.Fields.OrderBy(f => f.DisplayOrder))
            .FirstOrDefaultAsync(l => l.Id == id, cancellationToken);
    }

    public async Task<UILayout?> GetByObjectTypeAndNameAsync(string objectType, string name, CancellationToken cancellationToken = default)
    {
        return await _context.UILayouts
            .Include(l => l.Sections.OrderBy(s => s.DisplayOrder))
                .ThenInclude(s => s.Fields.OrderBy(f => f.DisplayOrder))
            .FirstOrDefaultAsync(l => l.ObjectType == objectType && l.Name == name, cancellationToken);
    }

    public async Task<UILayout?> GetDefaultLayoutAsync(string objectType, CancellationToken cancellationToken = default)
    {
        return await _context.UILayouts
            .Include(l => l.Sections.OrderBy(s => s.DisplayOrder))
                .ThenInclude(s => s.Fields.OrderBy(f => f.DisplayOrder))
            .FirstOrDefaultAsync(l => l.ObjectType == objectType && l.IsDefault, cancellationToken);
    }

    public async Task<List<UILayout>> GetLayoutsForObjectTypeAsync(string objectType, CancellationToken cancellationToken = default)
    {
        return await _context.UILayouts
            .Include(l => l.Sections.OrderBy(s => s.DisplayOrder))
                .ThenInclude(s => s.Fields.OrderBy(f => f.DisplayOrder))
            .Where(l => l.ObjectType == objectType)
            .OrderBy(l => l.Name)
            .ToListAsync(cancellationToken);
    }

    public async Task<List<UILayout>> GetLayoutsForRoleAsync(string objectType, string roleName, CancellationToken cancellationToken = default)
    {
        return await _context.UILayouts
            .Include(l => l.Sections.OrderBy(s => s.DisplayOrder))
                .ThenInclude(s => s.Fields.OrderBy(f => f.DisplayOrder))
            .Where(l => l.ObjectType == objectType && 
                       (l.ApplicableRoles.Count == 0 || l.ApplicableRoles.Contains(roleName)))
            .OrderBy(l => l.Name)
            .ToListAsync(cancellationToken);
    }

    public async Task<UILayout> CreateAsync(UILayout layout, CancellationToken cancellationToken = default)
    {
        layout.CreatedAt = DateTime.UtcNow;
        layout.UpdatedAt = DateTime.UtcNow;
        
        _context.UILayouts.Add(layout);
        await _context.SaveChangesAsync(cancellationToken);
        
        return await GetByIdAsync(layout.Id, cancellationToken) ?? layout;
    }

    public async Task<UILayout> UpdateAsync(UILayout layout, CancellationToken cancellationToken = default)
    {
        layout.UpdatedAt = DateTime.UtcNow;
        
        _context.UILayouts.Update(layout);
        await _context.SaveChangesAsync(cancellationToken);
        
        return await GetByIdAsync(layout.Id, cancellationToken) ?? layout;
    }

    public async Task<bool> DeleteAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var layout = await _context.UILayouts.FindAsync(new object[] { id }, cancellationToken);
        if (layout == null)
            return false;

        _context.UILayouts.Remove(layout);
        await _context.SaveChangesAsync(cancellationToken);
        return true;
    }

    public async Task<bool> ExistsAsync(string objectType, string name, Guid? excludeId = null, CancellationToken cancellationToken = default)
    {
        var query = _context.UILayouts.Where(l => l.ObjectType == objectType && l.Name == name);
        
        if (excludeId.HasValue)
        {
            query = query.Where(l => l.Id != excludeId.Value);
        }
        
        return await query.AnyAsync(cancellationToken);
    }
}