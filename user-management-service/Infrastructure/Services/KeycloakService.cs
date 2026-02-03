using Microsoft.Extensions.Options;
using System.Text;
using System.Text.Json;
using UserManagementService.Application.DTOs;
using UserManagementService.Application.Interfaces;
using UserManagementService.Infrastructure.Configuration;

namespace UserManagementService.Infrastructure.Services;

/// <summary>
/// Service for integrating with Keycloak identity provider
/// </summary>
public class KeycloakService : IKeycloakService
{
    private readonly HttpClient _httpClient;
    private readonly KeycloakSettings _keycloakSettings;
    private readonly ILogger<KeycloakService> _logger;
    private string? _adminToken;
    private DateTime _adminTokenExpiry = DateTime.MinValue;

    public KeycloakService(HttpClient httpClient, IOptions<KeycloakSettings> keycloakSettings, ILogger<KeycloakService> logger)
    {
        _httpClient = httpClient;
        _keycloakSettings = keycloakSettings.Value;
        _logger = logger;
        
        // Configure HttpClient base address
        _httpClient.BaseAddress = new Uri(_keycloakSettings.BaseUrl);
        _httpClient.DefaultRequestHeaders.Add("Accept", "application/json");
    }

    public async Task<KeycloakTokenResponse?> AuthenticateAsync(string username, string password)
    {
        try
        {
            var tokenRequest = new Dictionary<string, string>
            {
                ["grant_type"] = "password",
                ["client_id"] = _keycloakSettings.ClientId,
                ["client_secret"] = _keycloakSettings.ClientSecret,
                ["username"] = username,
                ["password"] = password,
                ["scope"] = "openid profile email"
            };

            var content = new FormUrlEncodedContent(tokenRequest);
            var response = await _httpClient.PostAsync(_keycloakSettings.TokenEndpoint.Replace(_keycloakSettings.BaseUrl, ""), content);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var tokenResponse = JsonSerializer.Deserialize<KeycloakTokenResponse>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                _logger.LogInformation("User {Username} authenticated successfully with Keycloak", username);
                return tokenResponse;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogWarning("Authentication failed for user {Username}. Status: {StatusCode}, Error: {Error}", 
                username, response.StatusCode, errorContent);
            
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error authenticating user {Username} with Keycloak", username);
            return null;
        }
    }

    public async Task<KeycloakTokenResponse?> RefreshTokenAsync(string refreshToken)
    {
        try
        {
            var tokenRequest = new Dictionary<string, string>
            {
                ["grant_type"] = "refresh_token",
                ["client_id"] = _keycloakSettings.ClientId,
                ["client_secret"] = _keycloakSettings.ClientSecret,
                ["refresh_token"] = refreshToken
            };

            var content = new FormUrlEncodedContent(tokenRequest);
            var response = await _httpClient.PostAsync(_keycloakSettings.TokenEndpoint.Replace(_keycloakSettings.BaseUrl, ""), content);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                return JsonSerializer.Deserialize<KeycloakTokenResponse>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });
            }

            _logger.LogWarning("Token refresh failed. Status: {StatusCode}", response.StatusCode);
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error refreshing token with Keycloak");
            return null;
        }
    }

    public async Task<bool> ValidateTokenAsync(string accessToken)
    {
        try
        {
            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", accessToken);
            var response = await _httpClient.GetAsync(_keycloakSettings.UserInfoEndpoint.Replace(_keycloakSettings.BaseUrl, ""));
            
            return response.IsSuccessStatusCode;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error validating token with Keycloak");
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<KeycloakUserInfo?> GetUserInfoAsync(string accessToken)
    {
        try
        {
            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", accessToken);
            var response = await _httpClient.GetAsync(_keycloakSettings.UserInfoEndpoint.Replace(_keycloakSettings.BaseUrl, ""));

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                return JsonSerializer.Deserialize<KeycloakUserInfo>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });
            }

            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting user info from Keycloak");
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<string?> CreateUserAsync(CreateKeycloakUserRequest request)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                _logger.LogError("Failed to get admin token for user creation");
                return null;
            }

            var json = JsonSerializer.Serialize(request, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PostAsync($"{_keycloakSettings.AdminApiUrl}/users", content);

            if (response.IsSuccessStatusCode)
            {
                // Extract user ID from Location header
                var locationHeader = response.Headers.Location?.ToString();
                if (!string.IsNullOrEmpty(locationHeader))
                {
                    var userId = locationHeader.Split('/').Last();
                    _logger.LogInformation("User {Username} created successfully in Keycloak with ID {UserId}", request.Username, userId);
                    return userId;
                }
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to create user {Username} in Keycloak. Status: {StatusCode}, Error: {Error}", 
                request.Username, response.StatusCode, errorContent);
            
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating user {Username} in Keycloak", request.Username);
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> UpdateUserAsync(string keycloakUserId, UpdateKeycloakUserRequest request)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            var json = JsonSerializer.Serialize(request, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PutAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("User {UserId} updated successfully in Keycloak", keycloakUserId);
                return true;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to update user {UserId} in Keycloak. Status: {StatusCode}, Error: {Error}", 
                keycloakUserId, response.StatusCode, errorContent);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating user {UserId} in Keycloak", keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> DeleteUserAsync(string keycloakUserId)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.DeleteAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}");

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("User {UserId} deleted successfully from Keycloak", keycloakUserId);
                return true;
            }

            _logger.LogError("Failed to delete user {UserId} from Keycloak. Status: {StatusCode}", 
                keycloakUserId, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting user {UserId} from Keycloak", keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<KeycloakUser?> GetUserByIdAsync(string keycloakUserId)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return null;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                return JsonSerializer.Deserialize<KeycloakUser>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });
            }

            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting user {UserId} from Keycloak", keycloakUserId);
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<KeycloakUser?> GetUserByUsernameAsync(string username)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return null;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/users?username={Uri.EscapeDataString(username)}");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var users = JsonSerializer.Deserialize<KeycloakUser[]>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                return users?.FirstOrDefault(u => u.Username.Equals(username, StringComparison.OrdinalIgnoreCase));
            }

            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting user by username {Username} from Keycloak", username);
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<KeycloakUser?> GetUserByEmailAsync(string email)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return null;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/users?email={Uri.EscapeDataString(email)}");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var users = JsonSerializer.Deserialize<KeycloakUser[]>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                return users?.FirstOrDefault(u => u.Email.Equals(email, StringComparison.OrdinalIgnoreCase));
            }

            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting user by email {Email} from Keycloak", email);
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> AssignRoleToUserAsync(string keycloakUserId, string roleName)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            // First, get the role by name
            var role = await GetRoleByNameAsync(roleName);
            if (role == null)
            {
                _logger.LogError("Role {RoleName} not found in Keycloak", roleName);
                return false;
            }

            var roleAssignment = new[] { role };
            var json = JsonSerializer.Serialize(roleAssignment, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PostAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}/role-mappings/realm", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Role {RoleName} assigned to user {UserId} in Keycloak", roleName, keycloakUserId);
                return true;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to assign role {RoleName} to user {UserId} in Keycloak. Status: {StatusCode}, Error: {Error}", 
                roleName, keycloakUserId, response.StatusCode, errorContent);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error assigning role {RoleName} to user {UserId} in Keycloak", roleName, keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> RemoveRoleFromUserAsync(string keycloakUserId, string roleName)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            // First, get the role by name
            var role = await GetRoleByNameAsync(roleName);
            if (role == null)
            {
                _logger.LogError("Role {RoleName} not found in Keycloak", roleName);
                return false;
            }

            var roleAssignment = new[] { role };
            var json = JsonSerializer.Serialize(roleAssignment, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var request = new HttpRequestMessage(HttpMethod.Delete, $"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}/role-mappings/realm")
            {
                Content = content
            };
            var response = await _httpClient.SendAsync(request);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Role {RoleName} removed from user {UserId} in Keycloak", roleName, keycloakUserId);
                return true;
            }

            _logger.LogError("Failed to remove role {RoleName} from user {UserId} in Keycloak. Status: {StatusCode}", 
                roleName, keycloakUserId, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error removing role {RoleName} from user {UserId} in Keycloak", roleName, keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<IEnumerable<KeycloakRole>> GetUserRolesAsync(string keycloakUserId)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return Enumerable.Empty<KeycloakRole>();
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}/role-mappings/realm");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var roles = JsonSerializer.Deserialize<KeycloakRole[]>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                return roles ?? Enumerable.Empty<KeycloakRole>();
            }

            return Enumerable.Empty<KeycloakRole>();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting roles for user {UserId} from Keycloak", keycloakUserId);
            return Enumerable.Empty<KeycloakRole>();
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> CreateRoleAsync(string roleName, string? description = null)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            var roleRequest = new
            {
                name = roleName,
                description = description ?? $"Role: {roleName}",
                composite = false,
                clientRole = false
            };

            var json = JsonSerializer.Serialize(roleRequest, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PostAsync($"{_keycloakSettings.AdminApiUrl}/roles", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Role {RoleName} created successfully in Keycloak", roleName);
                return true;
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to create role {RoleName} in Keycloak. Status: {StatusCode}, Error: {Error}", 
                roleName, response.StatusCode, errorContent);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error creating role {RoleName} in Keycloak", roleName);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> UpdateRoleAsync(string roleName, string? newName = null, string? description = null)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            var updateRequest = new Dictionary<string, object>();
            if (!string.IsNullOrEmpty(newName))
                updateRequest["name"] = newName;
            if (!string.IsNullOrEmpty(description))
                updateRequest["description"] = description;

            if (!updateRequest.Any())
                return true; // Nothing to update

            var json = JsonSerializer.Serialize(updateRequest, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PutAsync($"{_keycloakSettings.AdminApiUrl}/roles/{Uri.EscapeDataString(roleName)}", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Role {RoleName} updated successfully in Keycloak", roleName);
                return true;
            }

            _logger.LogError("Failed to update role {RoleName} in Keycloak. Status: {StatusCode}", 
                roleName, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error updating role {RoleName} in Keycloak", roleName);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> DeleteRoleAsync(string roleName)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.DeleteAsync($"{_keycloakSettings.AdminApiUrl}/roles/{Uri.EscapeDataString(roleName)}");

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Role {RoleName} deleted successfully from Keycloak", roleName);
                return true;
            }

            _logger.LogError("Failed to delete role {RoleName} from Keycloak. Status: {StatusCode}", 
                roleName, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error deleting role {RoleName} from Keycloak", roleName);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<IEnumerable<KeycloakRole>> GetRolesAsync()
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return Enumerable.Empty<KeycloakRole>();
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/roles");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var roles = JsonSerializer.Deserialize<KeycloakRole[]>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                return roles ?? Enumerable.Empty<KeycloakRole>();
            }

            return Enumerable.Empty<KeycloakRole>();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting roles from Keycloak");
            return Enumerable.Empty<KeycloakRole>();
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> InitiatePasswordResetAsync(string keycloakUserId)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            var resetRequest = new[] { "UPDATE_PASSWORD" };
            var json = JsonSerializer.Serialize(resetRequest);
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PutAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}/execute-actions-email", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Password reset initiated for user {UserId} in Keycloak", keycloakUserId);
                return true;
            }

            _logger.LogError("Failed to initiate password reset for user {UserId} in Keycloak. Status: {StatusCode}", 
                keycloakUserId, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error initiating password reset for user {UserId} in Keycloak", keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> SetUserPasswordAsync(string keycloakUserId, string password, bool temporary = false)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return false;
            }

            var passwordRequest = new
            {
                type = "password",
                value = password,
                temporary = temporary
            };

            var json = JsonSerializer.Serialize(passwordRequest, new JsonSerializerOptions
            {
                PropertyNamingPolicy = JsonNamingPolicy.CamelCase
            });
            var content = new StringContent(json, Encoding.UTF8, "application/json");

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.PutAsync($"{_keycloakSettings.AdminApiUrl}/users/{keycloakUserId}/reset-password", content);

            if (response.IsSuccessStatusCode)
            {
                _logger.LogInformation("Password set for user {UserId} in Keycloak", keycloakUserId);
                return true;
            }

            _logger.LogError("Failed to set password for user {UserId} in Keycloak. Status: {StatusCode}", 
                keycloakUserId, response.StatusCode);
            
            return false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error setting password for user {UserId} in Keycloak", keycloakUserId);
            return false;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }

    public async Task<bool> SetUserEnabledAsync(string keycloakUserId, bool enabled)
    {
        try
        {
            var updateRequest = new UpdateKeycloakUserRequest
            {
                Enabled = enabled
            };

            return await UpdateUserAsync(keycloakUserId, updateRequest);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error setting user {UserId} enabled status to {Enabled} in Keycloak", keycloakUserId, enabled);
            return false;
        }
    }

    public async Task<string?> GetAdminTokenAsync()
    {
        try
        {
            // Check if we have a valid admin token
            if (!string.IsNullOrEmpty(_adminToken) && DateTime.UtcNow < _adminTokenExpiry)
            {
                return _adminToken;
            }

            var tokenRequest = new Dictionary<string, string>
            {
                ["grant_type"] = "password",
                ["client_id"] = "admin-cli",
                ["username"] = _keycloakSettings.AdminUsername,
                ["password"] = _keycloakSettings.AdminPassword
            };

            var content = new FormUrlEncodedContent(tokenRequest);
            var response = await _httpClient.PostAsync($"/realms/master/protocol/openid-connect/token", content);

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                var tokenResponse = JsonSerializer.Deserialize<KeycloakTokenResponse>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });

                if (tokenResponse != null)
                {
                    _adminToken = tokenResponse.AccessToken;
                    _adminTokenExpiry = DateTime.UtcNow.AddSeconds(tokenResponse.ExpiresIn - 30); // Refresh 30 seconds before expiry
                    
                    _logger.LogDebug("Admin token obtained successfully");
                    return _adminToken;
                }
            }

            var errorContent = await response.Content.ReadAsStringAsync();
            _logger.LogError("Failed to get admin token from Keycloak. Status: {StatusCode}, Error: {Error}", 
                response.StatusCode, errorContent);
            
            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting admin token from Keycloak");
            return null;
        }
    }

    private async Task<KeycloakRole?> GetRoleByNameAsync(string roleName)
    {
        try
        {
            var adminToken = await GetAdminTokenAsync();
            if (string.IsNullOrEmpty(adminToken))
            {
                return null;
            }

            _httpClient.DefaultRequestHeaders.Authorization = new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", adminToken);
            var response = await _httpClient.GetAsync($"{_keycloakSettings.AdminApiUrl}/roles/{Uri.EscapeDataString(roleName)}");

            if (response.IsSuccessStatusCode)
            {
                var responseContent = await response.Content.ReadAsStringAsync();
                return JsonSerializer.Deserialize<KeycloakRole>(responseContent, new JsonSerializerOptions
                {
                    PropertyNamingPolicy = JsonNamingPolicy.CamelCase
                });
            }

            return null;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error getting role {RoleName} from Keycloak", roleName);
            return null;
        }
        finally
        {
            _httpClient.DefaultRequestHeaders.Authorization = null;
        }
    }
}