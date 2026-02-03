using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using FluentValidation;

namespace UserManagementService.Controllers;

/// <summary>
/// Controller for authentication operations
/// </summary>
[ApiController]
[Route("api/[controller]")]
public class AuthController : ControllerBase
{
    private readonly IAuthenticationService _authenticationService;
    private readonly IValidator<LoginRequest> _loginValidator;
    private readonly ILogger<AuthController> _logger;

    public AuthController(
        IAuthenticationService authenticationService,
        IValidator<LoginRequest> loginValidator,
        ILogger<AuthController> logger)
    {
        _authenticationService = authenticationService;
        _loginValidator = loginValidator;
        _logger = logger;
    }

    /// <summary>
    /// Authenticates a user with username and password
    /// </summary>
    /// <param name="request">Login credentials</param>
    /// <returns>Authentication result with tokens</returns>
    [HttpPost("login")]
    [ProducesResponseType(typeof(AuthenticationResult), 200)]
    [ProducesResponseType(typeof(ValidationProblemDetails), 400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> Login([FromBody] LoginRequest request)
    {
        try
        {
            // Validate request
            var validationResult = await _loginValidator.ValidateAsync(request);
            if (!validationResult.IsValid)
            {
                return BadRequest(validationResult.Errors);
            }

            var result = await _authenticationService.AuthenticateAsync(request);
            
            if (result.IsSuccess)
            {
                _logger.LogInformation("User {Username} logged in successfully", request.Username);
                return Ok(result);
            }

            _logger.LogWarning("Login failed for user {Username}: {Error}", request.Username, result.ErrorMessage);
            return Unauthorized(new { message = result.ErrorMessage });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during login for user {Username}", request.Username);
            return StatusCode(500, new { message = "An error occurred during login" });
        }
    }

    /// <summary>
    /// Refreshes an access token using a refresh token
    /// </summary>
    /// <param name="request">Refresh token request</param>
    /// <returns>New access token</returns>
    [HttpPost("refresh")]
    [ProducesResponseType(typeof(TokenRefreshResult), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> RefreshToken([FromBody] RefreshTokenRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.RefreshToken))
            {
                return BadRequest(new { message = "Refresh token is required" });
            }

            var result = await _authenticationService.RefreshTokenAsync(request.RefreshToken);
            
            if (result.IsSuccess)
            {
                _logger.LogDebug("Token refreshed successfully");
                return Ok(result);
            }

            _logger.LogWarning("Token refresh failed: {Error}", result.ErrorMessage);
            return Unauthorized(new { message = result.ErrorMessage });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during token refresh");
            return StatusCode(500, new { message = "An error occurred during token refresh" });
        }
    }

    /// <summary>
    /// Logs out a user by revoking their token
    /// </summary>
    /// <returns>Logout result</returns>
    [HttpPost("logout")]
    [Authorize]
    [ProducesResponseType(200)]
    public async Task<IActionResult> Logout()
    {
        try
        {
            var token = HttpContext.Request.Headers["Authorization"].FirstOrDefault()?.Split(" ").Last();
            if (!string.IsNullOrEmpty(token))
            {
                await _authenticationService.RevokeTokenAsync(token);
            }

            _logger.LogInformation("User logged out successfully");
            return Ok(new { message = "Logged out successfully" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during logout");
            return StatusCode(500, new { message = "An error occurred during logout" });
        }
    }

    /// <summary>
    /// Initiates SSO authentication with external provider
    /// </summary>
    /// <param name="provider">SSO provider name</param>
    /// <param name="returnUrl">URL to return to after authentication</param>
    /// <returns>SSO login URL</returns>
    [HttpGet("sso/{provider}")]
    [ProducesResponseType(typeof(SSOUrlResult), 200)]
    [ProducesResponseType(400)]
    public async Task<IActionResult> InitiateSSOLogin(string provider, [FromQuery] string returnUrl)
    {
        try
        {
            if (string.IsNullOrEmpty(returnUrl))
            {
                return BadRequest(new { message = "Return URL is required" });
            }

            var result = await _authenticationService.GetSSOLoginUrlAsync(provider, returnUrl);
            
            if (result.IsSuccess)
            {
                _logger.LogInformation("SSO login URL generated for provider {Provider}", provider);
                return Ok(result);
            }

            _logger.LogWarning("Failed to generate SSO login URL for provider {Provider}: {Error}", provider, result.ErrorMessage);
            return BadRequest(new { message = result.ErrorMessage });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error generating SSO login URL for provider {Provider}", provider);
            return StatusCode(500, new { message = "An error occurred generating SSO login URL" });
        }
    }

    /// <summary>
    /// Handles SSO callback from external provider
    /// </summary>
    /// <param name="provider">SSO provider name</param>
    /// <param name="code">Authorization code from provider</param>
    /// <param name="state">State parameter for security</param>
    /// <returns>Authentication result</returns>
    [HttpGet("sso/{provider}/callback")]
    [ProducesResponseType(typeof(AuthenticationResult), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> HandleSSOCallback(string provider, [FromQuery] string code, [FromQuery] string state)
    {
        try
        {
            if (string.IsNullOrEmpty(code))
            {
                return BadRequest(new { message = "Authorization code is required" });
            }

            var result = await _authenticationService.HandleSSOCallbackAsync(provider, code, state);
            
            if (result.IsSuccess)
            {
                _logger.LogInformation("SSO authentication successful for provider {Provider}", provider);
                return Ok(result);
            }

            _logger.LogWarning("SSO authentication failed for provider {Provider}: {Error}", provider, result.ErrorMessage);
            return Unauthorized(new { message = result.ErrorMessage });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error handling SSO callback for provider {Provider}", provider);
            return StatusCode(500, new { message = "An error occurred during SSO authentication" });
        }
    }

    /// <summary>
    /// Authenticates with SSO token
    /// </summary>
    /// <param name="provider">SSO provider name</param>
    /// <param name="request">SSO token request</param>
    /// <returns>Authentication result</returns>
    [HttpPost("sso/{provider}/token")]
    [ProducesResponseType(typeof(AuthenticationResult), 200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> AuthenticateWithSSO(string provider, [FromBody] SSOTokenRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.Token))
            {
                return BadRequest(new { message = "SSO token is required" });
            }

            var result = await _authenticationService.AuthenticateWithSSOAsync(provider, request.Token);
            
            if (result.IsSuccess)
            {
                _logger.LogInformation("SSO token authentication successful for provider {Provider}", provider);
                return Ok(result);
            }

            _logger.LogWarning("SSO token authentication failed for provider {Provider}: {Error}", provider, result.ErrorMessage);
            return Unauthorized(new { message = result.ErrorMessage });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during SSO token authentication for provider {Provider}", provider);
            return StatusCode(500, new { message = "An error occurred during SSO authentication" });
        }
    }

    /// <summary>
    /// Initiates password reset process
    /// </summary>
    /// <param name="request">Password reset request</param>
    /// <returns>Password reset result</returns>
    [HttpPost("password/reset/initiate")]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    public async Task<IActionResult> InitiatePasswordReset([FromBody] InitiatePasswordResetRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.Email))
            {
                return BadRequest(new { message = "Email is required" });
            }

            var success = await _authenticationService.InitiatePasswordResetAsync(request.Email);
            
            // Always return success for security reasons (don't reveal if email exists)
            _logger.LogInformation("Password reset initiated for email {Email}", request.Email);
            return Ok(new { message = "If the email exists, a password reset link has been sent" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error initiating password reset for email {Email}", request.Email);
            return StatusCode(500, new { message = "An error occurred initiating password reset" });
        }
    }

    /// <summary>
    /// Resets password using reset token
    /// </summary>
    /// <param name="request">Password reset request</param>
    /// <returns>Password reset result</returns>
    [HttpPost("password/reset")]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    public async Task<IActionResult> ResetPassword([FromBody] ResetPasswordRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.Email) || string.IsNullOrEmpty(request.ResetToken) || string.IsNullOrEmpty(request.NewPassword))
            {
                return BadRequest(new { message = "Email, reset token, and new password are required" });
            }

            var success = await _authenticationService.ResetPasswordAsync(request);
            
            if (success)
            {
                _logger.LogInformation("Password reset completed for email {Email}", request.Email);
                return Ok(new { message = "Password reset successfully" });
            }

            _logger.LogWarning("Password reset failed for email {Email}", request.Email);
            return BadRequest(new { message = "Invalid reset token or email" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error resetting password for email {Email}", request.Email);
            return StatusCode(500, new { message = "An error occurred resetting password" });
        }
    }

    /// <summary>
    /// Changes user password
    /// </summary>
    /// <param name="request">Password change request</param>
    /// <returns>Password change result</returns>
    [HttpPost("password/change")]
    [Authorize]
    [ProducesResponseType(200)]
    [ProducesResponseType(400)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> ChangePassword([FromBody] ChangePasswordRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.CurrentPassword) || string.IsNullOrEmpty(request.NewPassword))
            {
                return BadRequest(new { message = "Current password and new password are required" });
            }

            // Get user ID from claims
            var userIdClaim = User.FindFirst(System.Security.Claims.ClaimTypes.NameIdentifier);
            if (userIdClaim == null || !Guid.TryParse(userIdClaim.Value, out var userId))
            {
                return Unauthorized(new { message = "Invalid user token" });
            }

            var success = await _authenticationService.ChangePasswordAsync(userId, request);
            
            if (success)
            {
                _logger.LogInformation("Password changed successfully for user {UserId}", userId);
                return Ok(new { message = "Password changed successfully" });
            }

            _logger.LogWarning("Password change failed for user {UserId}", userId);
            return BadRequest(new { message = "Invalid current password" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error changing password");
            return StatusCode(500, new { message = "An error occurred changing password" });
        }
    }

    /// <summary>
    /// Validates a token
    /// </summary>
    /// <param name="request">Token validation request</param>
    /// <returns>Token validation result</returns>
    [HttpPost("validate")]
    [ProducesResponseType(200)]
    [ProducesResponseType(401)]
    public async Task<IActionResult> ValidateToken([FromBody] ValidateTokenRequest request)
    {
        try
        {
            if (string.IsNullOrEmpty(request.Token))
            {
                return BadRequest(new { message = "Token is required" });
            }

            var isValid = await _authenticationService.ValidateTokenAsync(request.Token);
            
            if (isValid)
            {
                var userPrincipal = await _authenticationService.GetUserFromTokenAsync(request.Token);
                return Ok(new { 
                    valid = true, 
                    user = userPrincipal?.Identity?.Name 
                });
            }

            return Unauthorized(new { valid = false, message = "Invalid token" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error validating token");
            return StatusCode(500, new { message = "An error occurred validating token" });
        }
    }
}

/// <summary>
/// Request model for token refresh
/// </summary>
public class RefreshTokenRequest
{
    public string RefreshToken { get; set; } = string.Empty;
}

/// <summary>
/// Request model for SSO token authentication
/// </summary>
public class SSOTokenRequest
{
    public string Token { get; set; } = string.Empty;
}

/// <summary>
/// Request model for initiating password reset
/// </summary>
public class InitiatePasswordResetRequest
{
    public string Email { get; set; } = string.Empty;
}

/// <summary>
/// Request model for token validation
/// </summary>
public class ValidateTokenRequest
{
    public string Token { get; set; } = string.Empty;
}