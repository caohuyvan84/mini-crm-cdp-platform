using AutoMapper;
using UIConfigurationService.Application.DTOs;
using UIConfigurationService.Domain.Entities;
using UIConfigurationService.Infrastructure.Repositories;
using UIConfigurationService.Infrastructure.Caching;

namespace UIConfigurationService.Application.Services;

public class UILayoutService : IUILayoutService
{
    private readonly IUILayoutRepository _layoutRepository;
    private readonly ICacheService _cacheService;
    private readonly IMapper _mapper;
    private readonly ILogger<UILayoutService> _logger;

    public UILayoutService(
        IUILayoutRepository layoutRepository,
        ICacheService cacheService,
        IMapper mapper,
        ILogger<UILayoutService> logger)
    {
        _layoutRepository = layoutRepository;
        _cacheService = cacheService;
        _mapper = mapper;
        _logger = logger;
    }

    public async Task<UILayoutDto?> GetLayoutAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"layout:{id}";
        var cachedLayout = await _cacheService.GetAsync<UILayoutDto>(cacheKey, cancellationToken);
        
        if (cachedLayout != null)
        {
            return cachedLayout;
        }

        var layout = await _layoutRepository.GetByIdAsync(id, cancellationToken);
        if (layout == null)
            return null;

        var layoutDto = _mapper.Map<UILayoutDto>(layout);
        await _cacheService.SetAsync(cacheKey, layoutDto, TimeSpan.FromMinutes(30), cancellationToken);
        
        return layoutDto;
    }

    public async Task<UILayoutDto?> GetLayoutAsync(string objectType, string name, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"layout:{objectType}:{name}";
        var cachedLayout = await _cacheService.GetAsync<UILayoutDto>(cacheKey, cancellationToken);
        
        if (cachedLayout != null)
        {
            return cachedLayout;
        }

        var layout = await _layoutRepository.GetByObjectTypeAndNameAsync(objectType, name, cancellationToken);
        if (layout == null)
            return null;

        var layoutDto = _mapper.Map<UILayoutDto>(layout);
        await _cacheService.SetAsync(cacheKey, layoutDto, TimeSpan.FromMinutes(30), cancellationToken);
        
        return layoutDto;
    }

    public async Task<UILayoutDto?> GetDefaultLayoutAsync(string objectType, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"layout:default:{objectType}";
        var cachedLayout = await _cacheService.GetAsync<UILayoutDto>(cacheKey, cancellationToken);
        
        if (cachedLayout != null)
        {
            return cachedLayout;
        }

        var layout = await _layoutRepository.GetDefaultLayoutAsync(objectType, cancellationToken);
        if (layout == null)
        {
            // If no default layout exists, create a basic one
            return await CreateDefaultLayoutForObjectType(objectType, cancellationToken);
        }

        var layoutDto = _mapper.Map<UILayoutDto>(layout);
        await _cacheService.SetAsync(cacheKey, layoutDto, TimeSpan.FromMinutes(30), cancellationToken);
        
        return layoutDto;
    }

    public async Task<List<UILayoutDto>> GetLayoutsForObjectTypeAsync(string objectType, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"layouts:objectType:{objectType}";
        var cachedLayouts = await _cacheService.GetAsync<List<UILayoutDto>>(cacheKey, cancellationToken);
        
        if (cachedLayouts != null)
        {
            return cachedLayouts;
        }

        var layouts = await _layoutRepository.GetLayoutsForObjectTypeAsync(objectType, cancellationToken);
        var layoutDtos = _mapper.Map<List<UILayoutDto>>(layouts);
        
        await _cacheService.SetAsync(cacheKey, layoutDtos, TimeSpan.FromMinutes(15), cancellationToken);
        
        return layoutDtos;
    }

    public async Task<List<UILayoutDto>> GetLayoutsForRoleAsync(string objectType, string roleName, CancellationToken cancellationToken = default)
    {
        var cacheKey = $"layouts:objectType:{objectType}:role:{roleName}";
        var cachedLayouts = await _cacheService.GetAsync<List<UILayoutDto>>(cacheKey, cancellationToken);
        
        if (cachedLayouts != null)
        {
            return cachedLayouts;
        }

        var layouts = await _layoutRepository.GetLayoutsForRoleAsync(objectType, roleName, cancellationToken);
        var layoutDtos = _mapper.Map<List<UILayoutDto>>(layouts);
        
        await _cacheService.SetAsync(cacheKey, layoutDtos, TimeSpan.FromMinutes(15), cancellationToken);
        
        return layoutDtos;
    }

    public async Task<UILayoutDto> CreateLayoutAsync(CreateUILayoutRequest request, Guid createdBy, CancellationToken cancellationToken = default)
    {
        // Check if layout with same name already exists for this object type
        var existingLayout = await _layoutRepository.ExistsAsync(request.ObjectType, request.Name, excludeId: null, cancellationToken);
        if (existingLayout)
        {
            throw new InvalidOperationException($"Layout with name '{request.Name}' already exists for object type '{request.ObjectType}'");
        }

        var layout = _mapper.Map<UILayout>(request);
        layout.CreatedBy = createdBy;

        // If this is set as default, ensure no other layout is default for this object type
        if (request.IsDefault)
        {
            await ClearDefaultLayoutForObjectType(request.ObjectType, null, cancellationToken);
        }

        var createdLayout = await _layoutRepository.CreateAsync(layout, cancellationToken);
        var layoutDto = _mapper.Map<UILayoutDto>(createdLayout);

        // Invalidate cache
        await InvalidateLayoutCaches(request.ObjectType, cancellationToken);

        _logger.LogInformation("Created layout {LayoutName} for object type {ObjectType}", request.Name, request.ObjectType);
        
        return layoutDto;
    }

    public async Task<UILayoutDto> UpdateLayoutAsync(Guid id, CreateUILayoutRequest request, Guid updatedBy, CancellationToken cancellationToken = default)
    {
        var existingLayout = await _layoutRepository.GetByIdAsync(id, cancellationToken);
        if (existingLayout == null)
        {
            throw new InvalidOperationException($"Layout with ID {id} not found");
        }

        // Check if layout name conflicts with another layout (excluding current one)
        var nameConflict = await _layoutRepository.ExistsAsync(request.ObjectType, request.Name, id, cancellationToken);
        if (nameConflict)
        {
            throw new InvalidOperationException($"Layout with name '{request.Name}' already exists for object type '{request.ObjectType}'");
        }

        // Update layout properties
        existingLayout.Name = request.Name;
        existingLayout.IsDefault = request.IsDefault;
        existingLayout.ApplicableRoles = request.ApplicableRoles;
        existingLayout.UpdatedBy = updatedBy;
        existingLayout.Version++;

        // Clear existing sections and add new ones
        existingLayout.Sections.Clear();
        existingLayout.Sections = _mapper.Map<List<LayoutSection>>(request.Sections);

        // If this is set as default, ensure no other layout is default for this object type
        if (request.IsDefault)
        {
            await ClearDefaultLayoutForObjectType(request.ObjectType, id, cancellationToken);
        }

        var updatedLayout = await _layoutRepository.UpdateAsync(existingLayout, cancellationToken);
        var layoutDto = _mapper.Map<UILayoutDto>(updatedLayout);

        // Invalidate cache
        await InvalidateLayoutCaches(request.ObjectType, cancellationToken);
        await _cacheService.RemoveAsync($"layout:{id}", cancellationToken);

        _logger.LogInformation("Updated layout {LayoutName} for object type {ObjectType}", request.Name, request.ObjectType);
        
        return layoutDto;
    }

    public async Task<bool> DeleteLayoutAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var layout = await _layoutRepository.GetByIdAsync(id, cancellationToken);
        if (layout == null)
            return false;

        var deleted = await _layoutRepository.DeleteAsync(id, cancellationToken);
        
        if (deleted)
        {
            // Invalidate cache
            await InvalidateLayoutCaches(layout.ObjectType, cancellationToken);
            await _cacheService.RemoveAsync($"layout:{id}", cancellationToken);
            
            _logger.LogInformation("Deleted layout {LayoutName} for object type {ObjectType}", layout.Name, layout.ObjectType);
        }

        return deleted;
    }

    public async Task<UILayoutDto> SetDefaultLayoutAsync(Guid id, CancellationToken cancellationToken = default)
    {
        var layout = await _layoutRepository.GetByIdAsync(id, cancellationToken);
        if (layout == null)
        {
            throw new InvalidOperationException($"Layout with ID {id} not found");
        }

        // Clear default flag from other layouts for this object type
        await ClearDefaultLayoutForObjectType(layout.ObjectType, id, cancellationToken);

        // Set this layout as default
        layout.IsDefault = true;
        layout.UpdatedAt = DateTime.UtcNow;

        var updatedLayout = await _layoutRepository.UpdateAsync(layout, cancellationToken);
        var layoutDto = _mapper.Map<UILayoutDto>(updatedLayout);

        // Invalidate cache
        await InvalidateLayoutCaches(layout.ObjectType, cancellationToken);

        _logger.LogInformation("Set layout {LayoutName} as default for object type {ObjectType}", layout.Name, layout.ObjectType);
        
        return layoutDto;
    }

    private async Task<UILayoutDto> CreateDefaultLayoutForObjectType(string objectType, CancellationToken cancellationToken)
    {
        var defaultLayoutRequest = new CreateUILayoutRequest
        {
            ObjectType = objectType,
            Name = "Default Layout",
            IsDefault = true,
            Sections = new List<CreateLayoutSectionRequest>
            {
                new CreateLayoutSectionRequest
                {
                    Title = "General Information",
                    DisplayOrder = 1,
                    Collapsible = false,
                    Fields = new List<CreateFieldLayoutRequest>
                    {
                        new CreateFieldLayoutRequest
                        {
                            FieldName = "id",
                            DisplayName = "ID",
                            Width = 6,
                            Required = false,
                            ReadOnly = true,
                            DisplayOrder = 1
                        },
                        new CreateFieldLayoutRequest
                        {
                            FieldName = "created_at",
                            DisplayName = "Created At",
                            Width = 6,
                            Required = false,
                            ReadOnly = true,
                            DisplayOrder = 2
                        }
                    }
                }
            }
        };

        return await CreateLayoutAsync(defaultLayoutRequest, Guid.Empty, cancellationToken);
    }

    private async Task ClearDefaultLayoutForObjectType(string objectType, Guid? excludeId = null, CancellationToken cancellationToken = default)
    {
        var layouts = await _layoutRepository.GetLayoutsForObjectTypeAsync(objectType, cancellationToken);
        
        foreach (var layout in layouts.Where(l => l.IsDefault && l.Id != excludeId))
        {
            layout.IsDefault = false;
            layout.UpdatedAt = DateTime.UtcNow;
            await _layoutRepository.UpdateAsync(layout, cancellationToken);
        }
    }

    private async Task InvalidateLayoutCaches(string objectType, CancellationToken cancellationToken)
    {
        await _cacheService.RemoveAsync($"layouts:objectType:{objectType}", cancellationToken);
        await _cacheService.RemoveAsync($"layout:default:{objectType}", cancellationToken);
        await _cacheService.RemoveByPatternAsync($"layouts:objectType:{objectType}:role:*", cancellationToken);
    }
}