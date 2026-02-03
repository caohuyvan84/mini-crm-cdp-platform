using Microsoft.AspNetCore.Mvc;
using UIConfigurationService.Infrastructure.Data;

namespace UIConfigurationService.Controllers;

[ApiController]
[Route("api/v1/health")]
public class HealthController : ControllerBase
{
    private readonly UIConfigurationDbContext _context;
    private readonly ILogger<HealthController> _logger;

    public HealthController(UIConfigurationDbContext context, ILogger<HealthController> logger)
    {
        _context = context;
        _logger = logger;
    }

    /// <summary>
    /// Basic health check endpoint
    /// </summary>
    [HttpGet]
    public ActionResult GetHealth()
    {
        return Ok(new
        {
            status = "healthy",
            timestamp = DateTime.UtcNow,
            service = "UI Configuration Service",
            version = "1.0.0"
        });
    }

    /// <summary>
    /// Detailed health check with dependencies
    /// </summary>
    [HttpGet("detailed")]
    public async Task<ActionResult> GetDetailedHealth()
    {
        var healthChecks = new Dictionary<string, object>
        {
            { "service", "healthy" },
            { "timestamp", DateTime.UtcNow }
        };

        try
        {
            // Check database connectivity
            await _context.Database.CanConnectAsync();
            healthChecks["database"] = "healthy";
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Database health check failed");
            healthChecks["database"] = "unhealthy";
        }

        // Determine overall status
        var overallStatus = healthChecks.Values.All(v => v.ToString() == "healthy") ? "healthy" : "degraded";
        healthChecks["status"] = overallStatus;

        return Ok(healthChecks);
    }
}