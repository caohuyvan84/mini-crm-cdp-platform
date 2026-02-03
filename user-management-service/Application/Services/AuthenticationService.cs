using Microsoft.Extensions.Options;
using Microsoft.IdentityModel.Tokens;
using System.IdentityModel.Tokens.Jwt;
using System.Security.Claims;
using System.Text;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Infrastructure.Configuration;

namespace UserManagementService.Application.Services;

/// <summary>
/// Service for handling authentication operations with Keycloak integration
/// </summary>
public class AuthenticationService : IAuthenticationService
{
    private readonly IKeycloakService _keycloakService;
    private readonly IUserService _userService;
    private readonly IAuditService _auditService;
    private readonly JwtSettings _jwtSettings;
    private readonly ILogger<AuthenticationService> _logger;

    public AuthenticationService(
        IKeycloakService keycloakService,
        IUserService userService,
        IAuditService auditService,
        IOptions<JwtSettings> jwtSettings,
        ILogger<AuthenticationService> logger)
    {
        _keycloakService = keycloakService;
        _userService = userService;
        _auditService = auditService;
        _jwtSettings = jwtSettings.Value;
        _logger = logger;
    }

    public async Task<AuthenticationResult> AuthenticateAsync(LoginRequest request)
    {
        try
        {
            _logger.LogInformation("Attempting to authenticate user {Username}", request.Username);

            // Authenticate with Keycloak
            var keycloakResponse = await _keycloakService.AuthenticateAsync(request.Username, request.Password);
            if (keycloakResponse == null)
            {
                _logger.LogWarning("Authentication failed for user {Username} - invalid credentials", request.Username);
                
                await _auditService.LogEventAsync(new AuditLogRequest
                {
                    UserId = Guid.Empty, // Unknown user
                    Action = "Login Failed",
                    ResourceType = "Authentication",
                    Metadata = new Dictionary<string, object>
                    {
                        ["Username"] = request.Username,
                        ["Reason"] = "Invalid credentials"
                    }
                });

                return new AuthenticationResult
                {
                    IsSuccess = false,
                    ErrorMessage = "Invalid username or password"
                };
            }

            // Get user info from Keycloak
            var userInfo = await _keycloakService.GetUserInfoAsync(keycloakResponse.AccessToken);
            if (userInfo == null)
            {
                _logger.LogError("Failed to get user info from Keycloak for user {Username}", request.Username);
                return new AuthenticationResult
                {
                    IsSuccess = false,
                    ErrorMessage = "Authentication failed"
                };
            }

            // Get or create user in local database
            var user = await _userService.GetUserByUsernameAsync(request.Username);
            if (user == null)
            {
                // Create user from Keycloak info
                var createUserRequest = new CreateUserRequest
                {
                    Username = userInfo.PreferredUsername,
                    Email = userInfo.Email,
                    FirstName = userInfo.GivenName,
                    LastName = userInfo.FamilyName,
                    IsActive = true
                };

                user = await _userService.CreateUserAsync(createUserRequest);
            }
            else
            {
                // Update last login
                await _userService.UpdateLastLoginAsync(user.Id);
            }

            // Log successful authentication
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "Login Success",
                ResourceType = "Authentication",
                Metadata = new Dictionary<string, object>
                {
                    ["Username"] = request.Username,
                    ["LoginMethod"] = "Keycloak"
                }
            });

            _logger.LogInformation("User {Username} authenticated successfully", request.Username);

            return new AuthenticationResult
            {
                IsSuccess = true,
                AccessToken = keycloakResponse.AccessToken,
                RefreshToken = keycloakResponse.RefreshToken,
                ExpiresIn = keycloakResponse.ExpiresIn,
                ExpiresAt = DateTime.UtcNow.AddSeconds(keycloakResponse.ExpiresIn),
                User = user
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during authentication for user {Username}", request.Username);
            return new AuthenticationResult
            {
                IsSuccess = false,
                ErrorMessage = "Authentication failed due to system error"
            };
        }
    }

    public async Task<AuthenticationResult> AuthenticateWithSSOAsync(string provider, string token)
    {
        try
        {
            _logger.LogInformation("Attempting SSO authentication with provider {Provider}", provider);

            // Validate token with Keycloak
            var isValid = await _keycloakService.ValidateTokenAsync(token);
            if (!isValid)
            {
                _logger.LogWarning("SSO authentication failed - invalid token for provider {Provider}", provider);
                return new AuthenticationResult
                {
                    IsSuccess = false,
                    ErrorMessage = "Invalid SSO token"
                };
            }

            // Get user info from token
            var userInfo = await _keycloakService.GetUserInfoAsync(token);
            if (userInfo == null)
            {
                _logger.LogError("Failed to get user info from SSO token for provider {Provider}", provider);
                return new AuthenticationResult
                {
                    IsSuccess = false,
                    ErrorMessage = "SSO authentication failed"
                };
            }

            // Get or create user in local database
            var user = await _userService.GetUserByEmailAsync(userInfo.Email);
            if (user == null)
            {
                // Create user from SSO info
                var createUserRequest = new CreateUserRequest
                {
                    Username = userInfo.PreferredUsername,
                    Email = userInfo.Email,
                    FirstName = userInfo.GivenName,
                    LastName = userInfo.FamilyName,
                    IsActive = true
                };

                user = await _userService.CreateUserAsync(createUserRequest);
            }
            else
            {
                // Update last login
                await _userService.UpdateLastLoginAsync(user.Id);
            }

            // Log successful SSO authentication
            await _auditService.LogEventAsync(new AuditLogRequest
            {
                UserId = user.Id,
                Action = "SSO Login Success",
                ResourceType = "Authentication",
                Metadata = new Dictionary<string, object>
                {
                    ["Provider"] = provider,
                    ["Email"] = userInfo.Email
                }
            });

            _logger.LogInformation("User {Email} authenticated successfully via SSO provider {Provider}", userInfo.Email, provider);

            return new AuthenticationResult
            {
                IsSuccess = true,
                AccessToken = token,
                User = user
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during SSO authentication with provider {Provider}", provider);
            return new AuthenticationResult
            {
                IsSuccess = false,
                ErrorMessage = "SSO authentication failed due to system error"
            };
        }
    }

    public async Task<TokenRefreshResult> RefreshTokenAsync(string refreshToken)
    {
        try
        {
            _logger.LogDebug("Attempting to refresh token");

            var keycloakResponse = await _keycloakService.RefreshTokenAsync(refreshToken);
            if (keycloakResponse == null)
            {
                _logger.LogWarning("Token refresh failed - invalid refresh token");
                return new TokenRefreshResult
                {
                    IsSuccess = false,
                    ErrorMessage = "Invalid refresh token"
                };
            }

            _logger.LogDebug("Token refreshed successfully");

            return new TokenRefreshResult
            {
                IsSuccess = true,
                AccessToken = keycloakResponse.AccessToken,
                RefreshToken = keycloakResponse.RefreshToken,
                ExpiresIn = keycloakResponse.ExpiresIn,
                ExpiresAt = DateTime.UtcNow.AddSeconds(keycloakResponse.ExpiresIn)
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during token refresh");
            return new TokenRefreshResult
            {
                IsSuccess = false,
                ErrorMessage = "Token refresh failed due to system error"
            };
        }
    }

    public async Task<bool> ValidateTokenAsync(string token)
    {
        try
        {
            return await _keycloakService.ValidateTokenAsync(token);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error validating token");
            return false;
        }
    }

    public async Task RevokeTokenAsync(string token)
    {
        try
        {
            // Get user info from token before revoking
            var userInfo = await _keycloakService.GetUserInfoAsync(token);
            if (userInfo != null)
            {
                var user = await _userService.GetUserByEmailAsync(userInfo.Email);
                if (user != null)
                {
                    await _auditService.LogEventAsync(new AuditLogRequest
                    {
                        UserId = user.Id,
                        Action = "Logout",
                        ResourceType = "Authentication",
                        Metadata = new Dictionary<string, object>
                        {
                            ["Username"] = user.Username
                        }
                    });
                }
            }

            // Note: Keycloak doesn't have a direct token revocation endpoint for user tokens
            // Token revocation is handled by token expiration
            _logger.LogInformation("Token revocation logged");
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error during token revocation");
        }
    }

    public async Task<SSOUrlResult> GetSSOLoginUrlAsync(string provider, string returnUrl)
    {
        try
        {
            // This would typically generate a provider-specific SSO URL
            // For now, we'll return a generic Keycloak SSO URL
            var state = Guid.NewGuid().ToString();
            var loginUrl = $"{_jwtSettings.Issuer}/protocol/openid-connect/auth" +
                          $"?client_id={provider}" +
                          $"&redirect_uri={Uri.EscapeDataString(returnUrl)}" +
                          $"&response_type=code" +
                          $"&scope=openid profile email" +
                          $"&state={state}";

            return new SSOUrlResult
            {
                IsSuccess = true,
                LoginUrl = loginUrl,
                State = state
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error generating SSO login URL for provider {Provider}", provider);
            return new SSOUrlResult
            {
                IsSuccess = false,
                ErrorMessage = "Failed to generate SSO login URL"
            };
        }
    }

    public async Task<AuthenticationResult> HandleSSOCallbackAsync(string provider, string code, string state)
    {
        try
        {
            _logger.LogInformation("Handling SSO callback for provider {Provider}", provider);

            // This would typically exchange the authorization code for tokens
            // Implementation depends on the specific SSO provider
            // For now, we'll return a placeholder implementation

            return new AuthenticationResult
            {
                IsSuccess = false,
                ErrorMessage = "SSO callback handling not implemented for this provider"
            };
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error handling SSO callback for provider {Provider}", provider);
            return new AuthenticationResult
            {
                IsSuccess = false,
                ErrorMessage = "SSO callback handling failed"
            };
        }
    }

    public async Task<ClaimsPrincipal?> GetUserFromTokenAsync(string token)
    {
        try
        {
            var userInfo = await _keycloakService.GetUserInfoAsync(token);
            if (userInfo == null)
            {
                return null;
            }

            var user = await _userService.GetUserByEmailAsync(userInfo.Email);
            if (user == null)
            {
                return null;
            }

            var claims = new List<Claim>
            {
                new(ClaimTypes.NameIdentifier, user.Id.ToString()),
                new(ClaimTypes.Name, user.Username),
                new(ClaimTypes.Email, user.Email),
                new(ClaimTypes.GivenName, user.FirstName ?? string.Empty),
                new(ClaimTypes.Surname, user.LastName ?? string.Empty)
            };

            // Add role claims
            foreach (var role in user.Roles)
            {
                claims.Add(new Claim(ClaimTypes.Role, role.Name));
            }

            var identity = new ClaimsIdentity(claims, "Keycloak");
            return new ClaimsPrincipal(identity);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting user from token");
            return null;
        }
    }

    public async Task<bool> InitiatePasswordResetAsync(string email)
    {
        try
        {
            _logger.LogInformation("Initiating password reset for email {Email}", email);

            var user = await _userService.GetUserByEmailAsync(email);
            if (user == null)
            {
                _logger.LogWarning("Password reset requested for non-existent email {Email}", email);
                // Return true for security reasons (don't reveal if email exists)
                return true;
            }

            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                var success = await _keycloakService.InitiatePasswordResetAsync(user.KeycloakId);
                if (success)
                {
                    await _auditService.LogEventAsync(new AuditLogRequest
                    {
                        UserId = user.Id,
                        Action = "Password Reset Initiated",
                        ResourceType = "Authentication",
                        Metadata = new Dictionary<string, object>
                        {
                            ["Email"] = email
                        }
                    });

                    _logger.LogInformation("Password reset initiated successfully for user {UserId}", user.Id);
                }
                return success;
            }

            _logger.LogWarning("User {UserId} does not have Keycloak ID for password reset", user.Id);
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error initiating password reset for email {Email}", email);
            return false;
        }
    }

    public async Task<bool> ResetPasswordAsync(ResetPasswordRequest request)
    {
        try
        {
            _logger.LogInformation("Processing password reset for email {Email}", request.Email);

            var user = await _userService.GetUserByEmailAsync(request.Email);
            if (user == null)
            {
                _logger.LogWarning("Password reset attempted for non-existent email {Email}", request.Email);
                return false;
            }

            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                var success = await _keycloakService.SetUserPasswordAsync(user.KeycloakId, request.NewPassword, false);
                if (success)
                {
                    await _auditService.LogEventAsync(new AuditLogRequest
                    {
                        UserId = user.Id,
                        Action = "Password Reset Completed",
                        ResourceType = "Authentication",
                        Metadata = new Dictionary<string, object>
                        {
                            ["Email"] = request.Email
                        }
                    });

                    _logger.LogInformation("Password reset completed successfully for user {UserId}", user.Id);
                }
                return success;
            }

            _logger.LogWarning("User {UserId} does not have Keycloak ID for password reset", user.Id);
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error resetting password for email {Email}", request.Email);
            return false;
        }
    }

    public async Task<bool> ChangePasswordAsync(Guid userId, ChangePasswordRequest request)
    {
        try
        {
            _logger.LogInformation("Processing password change for user {UserId}", userId);

            var user = await _userService.GetUserByIdAsync(userId);
            if (user == null)
            {
                _logger.LogWarning("Password change attempted for non-existent user {UserId}", userId);
                return false;
            }

            // First verify current password by attempting authentication
            var authResult = await AuthenticateAsync(new LoginRequest
            {
                Username = user.Username,
                Password = request.CurrentPassword
            });

            if (!authResult.IsSuccess)
            {
                _logger.LogWarning("Password change failed - invalid current password for user {UserId}", userId);
                return false;
            }

            if (!string.IsNullOrEmpty(user.KeycloakId))
            {
                var success = await _keycloakService.SetUserPasswordAsync(user.KeycloakId, request.NewPassword, false);
                if (success)
                {
                    await _auditService.LogEventAsync(new AuditLogRequest
                    {
                        UserId = user.Id,
                        Action = "Password Changed",
                        ResourceType = "Authentication",
                        Metadata = new Dictionary<string, object>
                        {
                            ["Username"] = user.Username
                        }
                    });

                    _logger.LogInformation("Password changed successfully for user {UserId}", userId);
                }
                return success;
            }

            _logger.LogWarning("User {UserId} does not have Keycloak ID for password change", userId);
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error changing password for user {UserId}", userId);
            return false;
        }
    }
}