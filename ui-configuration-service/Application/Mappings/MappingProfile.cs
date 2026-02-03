using AutoMapper;
using UIConfigurationService.Application.DTOs;
using UIConfigurationService.Domain.Entities;

namespace UIConfigurationService.Application.Mappings;

public class MappingProfile : Profile
{
    public MappingProfile()
    {
        // UILayout mappings
        CreateMap<UILayout, UILayoutDto>();
        CreateMap<LayoutSection, LayoutSectionDto>();
        CreateMap<FieldLayout, FieldLayoutDto>();
        
        CreateMap<CreateUILayoutRequest, UILayout>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.Version, opt => opt.MapFrom(src => 1))
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.CreatedBy, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedBy, opt => opt.Ignore());
            
        CreateMap<CreateLayoutSectionRequest, LayoutSection>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.UILayoutId, opt => opt.Ignore())
            .ForMember(dest => dest.UILayout, opt => opt.Ignore());
            
        CreateMap<CreateFieldLayoutRequest, FieldLayout>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.LayoutSectionId, opt => opt.Ignore())
            .ForMember(dest => dest.LayoutSection, opt => opt.Ignore());

        // UserPreference mappings
        CreateMap<UserPreference, UserPreferenceDto>();
        CreateMap<CreateUserPreferenceRequest, UserPreference>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore());

        // Theme mappings
        CreateMap<Theme, ThemeDto>();
    }
}