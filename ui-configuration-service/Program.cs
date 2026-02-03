using Microsoft.EntityFrameworkCore;
using Serilog;
using UIConfigurationService.Infrastructure.Data;
using UIConfigurationService.Infrastructure.Repositories;
using UIConfigurationService.Infrastructure.Caching;
using UIConfigurationService.Application.Mappings;
using UIConfigurationService.Application.Services;
using UIConfigurationService.Application.Validators;
using FluentValidation;
using FluentValidation.AspNetCore;

var builder = WebApplication.CreateBuilder(args);

// Configure Serilog
Log.Logger = new LoggerConfiguration()
    .ReadFrom.Configuration(builder.Configuration)
    .Enrich.FromLogContext()
    .WriteTo.Console()
    .WriteTo.File("logs/ui-configuration-service-.txt", rollingInterval: RollingInterval.Day)
    .CreateLogger();

builder.Host.UseSerilog();

// Add services to the container
builder.Services.AddControllers();
builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen();

// Database configuration
builder.Services.AddDbContext<UIConfigurationDbContext>(options =>
    options.UseNpgsql(builder.Configuration.GetConnectionString("DefaultConnection")));

// Redis caching configuration
builder.Services.AddStackExchangeRedisCache(options =>
{
    options.Configuration = builder.Configuration.GetConnectionString("Redis");
    options.InstanceName = "UIConfigurationService";
});

// Register repositories
builder.Services.AddScoped<IUILayoutRepository, UILayoutRepository>();
builder.Services.AddScoped<IUserPreferenceRepository, UserPreferenceRepository>();

// Register services
builder.Services.AddScoped<ICacheService, RedisCacheService>();
builder.Services.AddScoped<IUILayoutService, UILayoutService>();
builder.Services.AddScoped<IUserPreferenceService, UserPreferenceService>();

// AutoMapper configuration
builder.Services.AddAutoMapper(typeof(MappingProfile));

// FluentValidation configuration
builder.Services.AddFluentValidationAutoValidation();
builder.Services.AddValidatorsFromAssemblyContaining<CreateUILayoutRequestValidator>();

// CORS configuration
builder.Services.AddCors(options =>
{
    options.AddPolicy("AllowAll", policy =>
    {
        policy.AllowAnyOrigin()
              .AllowAnyMethod()
              .AllowAnyHeader();
    });
});

// Health checks
builder.Services.AddHealthChecks()
    .AddDbContextCheck<UIConfigurationDbContext>()
    .AddRedis(builder.Configuration.GetConnectionString("Redis") ?? "localhost:6379");

var app = builder.Build();

// Configure the HTTP request pipeline
if (app.Environment.IsDevelopment())
{
    app.UseSwagger();
    app.UseSwaggerUI();
}

app.UseHttpsRedirection();
app.UseCors("AllowAll");
app.UseAuthorization();
app.MapControllers();
app.MapHealthChecks("/health");

// Ensure database is created
using (var scope = app.Services.CreateScope())
{
    var context = scope.ServiceProvider.GetRequiredService<UIConfigurationDbContext>();
    context.Database.EnsureCreated();
}

try
{
    Log.Information("Starting UI Configuration Service");
    app.Run();
}
catch (Exception ex)
{
    Log.Fatal(ex, "UI Configuration Service terminated unexpectedly");
}
finally
{
    Log.CloseAndFlush();
}