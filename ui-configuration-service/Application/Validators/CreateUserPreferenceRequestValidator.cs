using FluentValidation;
using UIConfigurationService.Application.DTOs;

namespace UIConfigurationService.Application.Validators;

public class CreateUserPreferenceRequestValidator : AbstractValidator<CreateUserPreferenceRequest>
{
    private static readonly string[] ValidPreferenceTypes = 
    {
        "column_visibility",
        "sort_order", 
        "filter_settings",
        "page_size",
        "theme_settings",
        "layout_preferences"
    };

    public CreateUserPreferenceRequestValidator()
    {
        RuleFor(x => x.UserId)
            .NotEmpty()
            .WithMessage("User ID is required");

        RuleFor(x => x.ObjectType)
            .NotEmpty()
            .WithMessage("Object type is required")
            .MaximumLength(100)
            .WithMessage("Object type must not exceed 100 characters")
            .Matches("^[a-zA-Z][a-zA-Z0-9_]*$")
            .WithMessage("Object type must start with a letter and contain only letters, numbers, and underscores");

        RuleFor(x => x.PreferenceType)
            .NotEmpty()
            .WithMessage("Preference type is required")
            .MaximumLength(100)
            .WithMessage("Preference type must not exceed 100 characters")
            .Must(type => ValidPreferenceTypes.Contains(type))
            .WithMessage($"Preference type must be one of: {string.Join(", ", ValidPreferenceTypes)}");

        RuleFor(x => x.PreferenceData)
            .NotNull()
            .WithMessage("Preference data is required")
            .Must(data => data.Count > 0)
            .WithMessage("Preference data must contain at least one key-value pair");

        // Validate specific preference types
        When(x => x.PreferenceType == "column_visibility", () =>
        {
            RuleFor(x => x.PreferenceData)
                .Must(data => data.ContainsKey("visibleColumns"))
                .WithMessage("Column visibility preferences must include 'visibleColumns'");
        });

        When(x => x.PreferenceType == "sort_order", () =>
        {
            RuleFor(x => x.PreferenceData)
                .Must(data => data.ContainsKey("sortField") && data.ContainsKey("sortDirection"))
                .WithMessage("Sort order preferences must include 'sortField' and 'sortDirection'");
        });

        When(x => x.PreferenceType == "page_size", () =>
        {
            RuleFor(x => x.PreferenceData)
                .Must(data => data.ContainsKey("pageSize") && 
                             data["pageSize"] is int pageSize && 
                             pageSize > 0 && pageSize <= 1000)
                .WithMessage("Page size must be between 1 and 1000");
        });
    }
}

public class UpdateUserPreferenceRequestValidator : AbstractValidator<UpdateUserPreferenceRequest>
{
    public UpdateUserPreferenceRequestValidator()
    {
        RuleFor(x => x.PreferenceData)
            .NotNull()
            .WithMessage("Preference data is required")
            .Must(data => data.Count > 0)
            .WithMessage("Preference data must contain at least one key-value pair");
    }
}