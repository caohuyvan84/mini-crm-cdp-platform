using Microsoft.Extensions.Options;
using System.Text;
using System.Text.Json;
using UserManagementService.Application.DTOs;
using UserManagementService.Infrastructure.Configuration;

namespace UserManagementService.Infrastructure.Services;

/// <summary>
/// Service for handling OAuth 2.0 and OpenID Connect flows
/// </summary>
public class OAuthService
{
    private readonly HttpClient _httpClient;
    private readonly KeycloakSettings _keycloakSettings;
    private readonly ILogger<OAuthService> _logger;

    public OAuthService(HttpClient httpClient, IOptions<KeycloakSettings> keycloakSettings, ILogger<OAuthService> logger)
    {
        _httpClient = httpClient;
        _keycloakSettings = keycloakSettings.Value;
        _logger = logger;
    }

    /// <summary>
    /// Exchanges authorization code for access token (Authorization Code Flow)
    /// </summary>
    public async Task<KeycloakTokenResponse?> ExchangeCodeForTokenAsync(string code, string redirectUri, string? codeVerifier = null)
    {
        try
        {
            var tokenRequest = new Dictionary<string, string>
            {
                ["grant_type"] = "authorization_code",
                ["client_id"] = _keycloakSettings.ClientId,
                ["client_secret"] = _keycloakSettings.ClientSecret,
                ["code"] = code,
                ["redirect_uri"] = redirectUri
            };

            // Add PKCE code verifier if provided
            if (!string.IsNullOrEmpty(codeVerifier))
            {
                tokenRequest["code_verifier"] = codeVerifier;
            }

            var content = new FormUrlEncodedContent(tokenRequest);
            var response = await _httpClient.PostAsync(_keycloakSettings.TokenEndpoint, content);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var tokenResponse = JsonSerializer.Deserialize<KeycloakTokenResponse>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                _logger.LogInformation("Authorization code exchanged successfully for access token");
                return tokenResponse;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to exchange authorization code for token. Status: {StatusCode}, Error: {Error}", 
                response.StatusCode, errorContent);
            
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error exchanging authorization code for token");
            return null;
        }
    }

    /// <summary>
    /// Gets client credentials token (Client Credentials Flow)
    /// </summary>
    public async Task<KeycloakTokenResponse?> GetClientCredentialsTokenAsync(string? scope = null)
    {
        try
        {
            var tokenRequest = new Dictionary<string, string>
            {
                ["grant_type"] = "client_credentials",
                ["client_id"] = _keycloakSettings.ClientId,
                ["client_secret"] = _keycloakSettings.ClientSecret
            };

            if (!string.IsNullOrEmpty(scope))
            {
                tokenRequest["scope"] = scope;
            }

            var content = new FormUrlEncodedContent(tokenRequest);
            var response = await _httpClient.PostAsync(_keycloakSettings.TokenEndpoint, content);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var tokenResponse = JsonSerializer.Deserialize<KeycloakTokenResponse>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                _logger.LogInformation("Client credentials token obtained successfully");
                return tokenResponse;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to get client credentials token. Status: {StatusCode}, Error: {Error}", 
                response.StatusCode, errorContent);
            
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting client credentials token");
            return null;
        }
    }

    /// <summary>
    /// Generates authorization URL for OAuth 2.0 flow
    /// </summary>
    public string GenerateAuthorizationUrl(string redirectUri, string? state = null, string? scope = null, string? codeChallenge = null, string? codeChallengeMethod = null)
    {
        var parameters = new Dictionary<string, string>
        {
            ["client_id"] = _keycloakSettings.ClientId,
            ["response_type"] = "code",
            ["redirect_uri"] = redirectUri,
            ["scope"] = scope ?? "openid profile email"
        };

        if (!string.IsNullOrEmpty(state))
        {
            parameters["state"] = state;
        }

        // Add PKCE parameters if provided
        if (!string.IsNullOrEmpty(codeChallenge))
        {
            parameters["code_challenge"] = codeChallenge;
            parameters["code_challenge_method"] = codeChallengeMethod ?? "S256";
        }

        var queryString = string.Join("&", parameters.Select(kvp => $"{Uri.EscapeDataString(kvp.Key)}={Uri.EscapeDataString(kvp.Value)}"));
        var authUrl = $"{_keycloakSettings.Authority}/protocol/openid-connect/auth?{queryString}";

        _logger.LogDebug("Generated authorization URL for redirect URI {RedirectUri}", redirectUri);
        return authUrl;
    }

    /// <summary>
    /// Generates logout URL for ending user session
    /// </summary>
    public string GenerateLogoutUrl(string? postLogoutRedirectUri = null, string? idTokenHint = null)
    {
        var parameters = new Dictionary<string, string>();

        if (!string.IsNullOrEmpty(postLogoutRedirectUri))
        {
            parameters["post_logout_redirect_uri"] = postLogoutRedirectUri;
        }

        if (!string.IsNullOrEmpty(idTokenHint))
        {
            parameters["id_token_hint"] = idTokenHint;
        }

        var queryString = parameters.Any() 
            ? "?" + string.Join("&", parameters.Select(kvp => $"{Uri.EscapeDataString(kvp.Key)}={Uri.EscapeDataString(kvp.Value)}"))
            : string.Empty;

        var logoutUrl = $"{_keycloakSettings.Authority}/protocol/openid-connect/logout{queryString}";

        _logger.LogDebug("Generated logout URL");
        return logoutUrl;
    }

    /// <summary>
    /// Validates ID token and extracts claims
    /// </summary>
    public async Task<Dictionary<string, object>?> ValidateIdTokenAsync(string idToken)
    {
        try
        {
            // This is a simplified validation - in production, you should validate the signature
            var tokenParts = idToken.Split('.');
            if (tokenParts.Length != 3)
            {
                _logger.LogWarning("Invalid ID token format");
                return null;
            }

            var payload = tokenParts[1];
            // Add padding if necessary
            while (payload.Length % 4 != 0)
            {
                payload += "=";
            }

            var payloadBytes = Convert.FromBase64String(payload);
            var payloadJson = Encoding.UTF8.GetString(payloadBytes);
            
            var claims = JsonSerializer.Deserialize<Dictionary<string, object>>(payloadJson);
            
            // Validate expiration
            if (claims != null && claims.TryGetValue("exp", out var expObj))
            {
                if (expObj is JsonElement expElement && expElement.TryGetInt64(out var exp))
                {
                    var expirationTime = DateTimeOffset.FromUnixTimeSeconds(exp);
                    if (expirationTime < DateTimeOffset.UtcNow)
                    {
                        _logger.LogWarning("ID token has expired");
                        return null;
                    }
                }
            }

            _logger.LogDebug("ID token validated successfully");
            return claims;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error validating ID token");
            return null;
        }
    }

    /// <summary>
    /// Revokes a token (access or refresh token)
    /// </summary>
    public async Task<bool> RevokeTokenAsync(string token, string tokenTypeHint = "access_token")
    {
        try
        {
            var revokeRequest = new Dictionary<string, string>
            {
                ["client_id"] = _keycloakSettings.ClientId,
                ["client_secret"] = _keycloakSettings.ClientSecret,
                ["token"] = token,
                ["token_type_hint"] = tokenTypeHint
            };

            var content = new FormUrlEncodedContent(revokeRequest);
            var revokeEndpoint = $"{_keycloakSettings.Authority}/protocol/openid-connect/revoke";
            var response = await _httpClient.PostAsync(revokeEndpoint, content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Token revoked successfully");
                return true;
            }

            _logger.LogWarning("Failed to revoke token. Status: {StatusCode}", response.StatusCode);
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error revoking token");
            return false;
        }
    }

    /// <summary>
    /// Gets OpenID Connect discovery document
    /// </summary>
    public async Task<Dictionary<string, object>?> GetDiscoveryDocumentAsync()
    {
        try
        {
            var discoveryEndpoint = $"{_keycloakSettings.Authority}/.well-known/openid_configuration";
            var response = await _httpClient.GetAsync(discoveryEndpoint);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var discoveryDoc = JsonSerializer.Deserialize<Dictionary<string, object>>(responseContent);
                
                _logger.LogDebug("Discovery document retrieved successfully");
                return discoveryDoc;
            }

            _logger.LogError("Failed to get discovery document. Status: {StatusCode}", response.StatusCode);
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting discovery document");
            return null;
        }
    }

    /// <summary>
    /// Generates PKCE code verifier and challenge for enhanced security
    /// </summary>
    public static (string CodeVerifier, string CodeChallenge) GeneratePkceParameters()
    {
        // Generate code verifier (43-128 characters)
        var codeVerifier = Convert.ToBase64String(System.Security.Cryptography.RandomNumberGenerator.GetBytes(32))
            .TrimEnd('=')
            .Replace('+', '-')
            .Replace('/', '_');

        // Generate code challenge (SHA256 hash of code verifier)
        using var sha256 = System.Security.Cryptography.SHA256.Create();
        var challengeBytes = sha256.ComputeHash(Encoding.UTF8.GetBytes(codeVerifier));
        var codeChallenge = Convert.ToBase64String(challengeBytes)
            .TrimEnd('=')
            .Replace('+', '-')
            .Replace('/', '_');

        return (codeVerifier, codeChallenge);
    }
}