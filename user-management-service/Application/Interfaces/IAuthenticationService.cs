using UserManagementService.Application.DTOs;
using System.Security.Claims;

namespace UserManagementService.Application.Interfaces;

/// <summary>
/// Interface for authentication operations with Keycloak integration
/// </summary>
public interface IAuthenticationService
{
    /// <summary>
    /// Authenticates a user with username and password
    /// </summary>
    Task<AuthenticationResult> AuthenticateAsync(LoginRequest request);

    /// <summary>
    /// Authenticates a user with SSO provider
    /// </summary>
    Task<AuthenticationResult> AuthenticateWithSSOAsync(string provider, string token);

    /// <summary>
    /// Refreshes an access token using a refresh token
    /// </summary>
    Task<TokenRefreshResult> RefreshTokenAsync(string refreshToken);

    /// <summary>
    /// Validates a JWT token
    /// </summary>
    Task<bool> ValidateTokenAsync(string token);

    /// <summary>
    /// Revokes a token (logout)
    /// </summary>
    Task RevokeTokenAsync(string token);

    /// <summary>
    /// Gets SSO login URL for external provider
    /// </summary>
    Task<SSOUrlResult> GetSSOLoginUrlAsync(string provider, string returnUrl);

    /// <summary>
    /// Handles SSO callback from external provider
    /// </summary>
    Task<AuthenticationResult> HandleSSOCallbackAsync(string provider, string code, string state);

    /// <summary>
    /// Gets user claims from token
    /// </summary>
    Task<ClaimsPrincipal?> GetUserFromTokenAsync(string token);

    /// <summary>
    /// Initiates password reset process
    /// </summary>
    Task<bool> InitiatePasswordResetAsync(string email);

    /// <summary>
    /// Resets password using reset token
    /// </summary>
    Task<bool> ResetPasswordAsync(ResetPasswordRequest request);

    /// <summary>
    /// Changes user password
    /// </summary>
    Task<bool> ChangePasswordAsync(Guid userId, ChangePasswordRequest request);
}