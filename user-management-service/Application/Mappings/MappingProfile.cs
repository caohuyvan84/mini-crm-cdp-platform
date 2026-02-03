using AutoMapper;
using UserManagementService.Application.DTOs;
using UserManagementService.Domain.Entities;

namespace UserManagementService.Application.Mappings;

/// <summary>
/// AutoMapper profile for mapping between entities and DTOs
/// </summary>
public class MappingProfile : Profile
{
    public MappingProfile()
    {
        // User mappings
        CreateMap<User, UserDto>()
            .ForMember(dest => dest.FullName, opt => opt.MapFrom(src => src.FullName))
            .ForMember(dest => dest.Roles, opt => opt.MapFrom(src => src.UserRoles.Select(ur => ur.Role)));

        CreateMap<CreateUserRequest, User>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.LastLoginAt, opt => opt.Ignore())
            .ForMember(dest => dest.KeycloakId, opt => opt.Ignore())
            .ForMember(dest => dest.ExternalProviderIds, opt => opt.Ignore())
            .ForMember(dest => dest.UserRoles, opt => opt.Ignore())
            .ForMember(dest => dest.AuditLogs, opt => opt.Ignore());

        // Role mappings
        CreateMap<Role, RoleDto>()
            .ForMember(dest => dest.Permissions, opt => opt.MapFrom(src => src.RolePermissions.Select(rp => rp.Permission)))
            .ForMember(dest => dest.UserCount, opt => opt.MapFrom(src => src.UserRoles.Count));

        CreateMap<CreateRoleRequest, Role>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.KeycloakRoleId, opt => opt.Ignore())
            .ForMember(dest => dest.UserRoles, opt => opt.Ignore())
            .ForMember(dest => dest.RolePermissions, opt => opt.Ignore());

        // Permission mappings
        CreateMap<Permission, PermissionDto>()
            .ForMember(dest => dest.FullName, opt => opt.MapFrom(src => src.FullName));

        CreateMap<CreatePermissionRequest, Permission>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.RolePermissions, opt => opt.Ignore());

        // Audit log mappings
        CreateMap<AuditLog, AuditLogDto>()
            .ForMember(dest => dest.Username, opt => opt.MapFrom(src => src.User.Username));

        CreateMap<AuditLogRequest, AuditLog>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.Timestamp, opt => opt.Ignore())
            .ForMember(dest => dest.User, opt => opt.Ignore())
            .ForMember(dest => dest.OldValues, opt => opt.MapFrom(src => 
                src.OldValues != null ? System.Text.Json.JsonSerializer.Serialize(src.OldValues, (System.Text.Json.JsonSerializerOptions?)null) : null))
            .ForMember(dest => dest.NewValues, opt => opt.MapFrom(src => 
                src.NewValues != null ? System.Text.Json.JsonSerializer.Serialize(src.NewValues, (System.Text.Json.JsonSerializerOptions?)null) : null))
            .ForMember(dest => dest.Metadata, opt => opt.MapFrom(src => 
                src.Metadata != null ? System.Text.Json.JsonSerializer.Serialize(src.Metadata, (System.Text.Json.JsonSerializerOptions?)null) : null));

        // Keycloak mappings
        CreateMap<CreateUserRequest, CreateKeycloakUserRequest>()
            .ForMember(dest => dest.Enabled, opt => opt.MapFrom(src => src.IsActive))
            .ForMember(dest => dest.EmailVerified, opt => opt.MapFrom(src => false))
            .ForMember(dest => dest.Credentials, opt => opt.Ignore())
            .ForMember(dest => dest.Attributes, opt => opt.Ignore());

        CreateMap<UpdateUserRequest, UpdateKeycloakUserRequest>()
            .ForMember(dest => dest.Enabled, opt => opt.MapFrom(src => src.IsActive))
            .ForMember(dest => dest.EmailVerified, opt => opt.Ignore())
            .ForMember(dest => dest.Attributes, opt => opt.Ignore());

        CreateMap<KeycloakUser, User>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.KeycloakId, opt => opt.MapFrom(src => src.Id))
            .ForMember(dest => dest.IsActive, opt => opt.MapFrom(src => src.Enabled))
            .ForMember(dest => dest.CreatedAt, opt => opt.MapFrom(src => 
                DateTimeOffset.FromUnixTimeMilliseconds(src.CreatedTimestamp).DateTime))
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.LastLoginAt, opt => opt.Ignore())
            .ForMember(dest => dest.ExternalProviderIds, opt => opt.Ignore())
            .ForMember(dest => dest.UserRoles, opt => opt.Ignore())
            .ForMember(dest => dest.AuditLogs, opt => opt.Ignore());

        CreateMap<KeycloakUserInfo, User>()
            .ForMember(dest => dest.Id, opt => opt.Ignore())
            .ForMember(dest => dest.Username, opt => opt.MapFrom(src => src.PreferredUsername))
            .ForMember(dest => dest.FirstName, opt => opt.MapFrom(src => src.GivenName))
            .ForMember(dest => dest.LastName, opt => opt.MapFrom(src => src.FamilyName))
            .ForMember(dest => dest.KeycloakId, opt => opt.MapFrom(src => src.Subject))
            .ForMember(dest => dest.IsActive, opt => opt.MapFrom(src => true))
            .ForMember(dest => dest.CreatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.UpdatedAt, opt => opt.Ignore())
            .ForMember(dest => dest.LastLoginAt, opt => opt.Ignore())
            .ForMember(dest => dest.ExternalProviderIds, opt => opt.Ignore())
            .ForMember(dest => dest.UserRoles, opt => opt.Ignore())
            .ForMember(dest => dest.AuditLogs, opt => opt.Ignore());
    }
}