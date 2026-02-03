using FluentValidation;
using UIConfigurationService.Application.DTOs;

namespace UIConfigurationService.Application.Validators;

public class CreateUILayoutRequestValidator : AbstractValidator<CreateUILayoutRequest>
{
    public CreateUILayoutRequestValidator()
    {
        RuleFor(x => x.ObjectType)
            .NotEmpty()
            .WithMessage("Object type is required")
            .MaximumLength(100)
            .WithMessage("Object type must not exceed 100 characters")
            .Matches("^[a-zA-Z][a-zA-Z0-9_]*$")
            .WithMessage("Object type must start with a letter and contain only letters, numbers, and underscores");

        RuleFor(x => x.Name)
            .NotEmpty()
            .WithMessage("Layout name is required")
            .MaximumLength(200)
            .WithMessage("Layout name must not exceed 200 characters");

        RuleFor(x => x.Sections)
            .NotEmpty()
            .WithMessage("At least one section is required");

        RuleForEach(x => x.Sections)
            .SetValidator(new CreateLayoutSectionRequestValidator());

        RuleFor(x => x.ApplicableRoles)
            .Must(roles => roles == null || roles.All(role => !string.IsNullOrWhiteSpace(role)))
            .WithMessage("All applicable roles must be valid non-empty strings");
    }
}

public class CreateLayoutSectionRequestValidator : AbstractValidator<CreateLayoutSectionRequest>
{
    public CreateLayoutSectionRequestValidator()
    {
        RuleFor(x => x.Title)
            .NotEmpty()
            .WithMessage("Section title is required")
            .MaximumLength(200)
            .WithMessage("Section title must not exceed 200 characters");

        RuleFor(x => x.DisplayOrder)
            .GreaterThanOrEqualTo(0)
            .WithMessage("Display order must be non-negative");

        RuleFor(x => x.Fields)
            .NotEmpty()
            .WithMessage("At least one field is required in each section");

        RuleForEach(x => x.Fields)
            .SetValidator(new CreateFieldLayoutRequestValidator());

        RuleFor(x => x.CssClass)
            .MaximumLength(100)
            .WithMessage("CSS class must not exceed 100 characters")
            .When(x => !string.IsNullOrEmpty(x.CssClass));
    }
}

public class CreateFieldLayoutRequestValidator : AbstractValidator<CreateFieldLayoutRequest>
{
    public CreateFieldLayoutRequestValidator()
    {
        RuleFor(x => x.FieldName)
            .NotEmpty()
            .WithMessage("Field name is required")
            .MaximumLength(100)
            .WithMessage("Field name must not exceed 100 characters")
            .Matches("^[a-zA-Z][a-zA-Z0-9_]*$")
            .WithMessage("Field name must start with a letter and contain only letters, numbers, and underscores");

        RuleFor(x => x.DisplayName)
            .NotEmpty()
            .WithMessage("Display name is required")
            .MaximumLength(200)
            .WithMessage("Display name must not exceed 200 characters");

        RuleFor(x => x.Width)
            .InclusiveBetween(1, 12)
            .WithMessage("Width must be between 1 and 12 (Bootstrap grid system)");

        RuleFor(x => x.DisplayOrder)
            .GreaterThanOrEqualTo(0)
            .WithMessage("Display order must be non-negative");

        RuleFor(x => x.ValidationMessage)
            .MaximumLength(500)
            .WithMessage("Validation message must not exceed 500 characters")
            .When(x => !string.IsNullOrEmpty(x.ValidationMessage));
    }
}