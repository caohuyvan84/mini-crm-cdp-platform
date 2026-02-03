# Keycloak Themes and Customization

This document provides comprehensive information about the custom CRM theme and security customizations for the Mini CRM/CDP Platform.

## Overview

The CRM theme provides a professional, branded experience across all Keycloak interfaces with enhanced security policies and two-factor authentication support.

## Theme Structure

```
themes/crm-theme/
├── login/                          # Login pages theme
│   ├── theme.properties           # Theme configuration
│   ├── login.ftl                  # Main login template
│   ├── template.ftl               # Base template
│   ├── resources/
│   │   ├── css/
│   │   │   └── crm-custom.css     # Custom styles
│   │   └── img/
│   │       └── logo.svg           # Company logo
│   └── messages/
│       ├── messages_en.properties # English messages
│       └── messages_vi.properties # Vietnamese messages
├── admin/                          # Admin console theme
│   ├── theme.properties
│   └── resources/css/admin.css
├── account/                        # Account management theme
│   ├── theme.properties
│   └── resources/css/account.css
└── email/                          # Email templates theme
    ├── theme.properties
    ├── html/
    │   ├── template.ftl
    │   └── emailVerification.ftl
    └── text/
```

## Design System

### Color Palette

```css
:root {
  /* Primary Colors */
  --crm-primary: #2563eb;        /* Main brand blue */
  --crm-primary-dark: #1d4ed8;   /* Darker blue for hover states */
  --crm-secondary: #64748b;      /* Secondary gray-blue */
  --crm-accent: #f59e0b;         /* Accent amber */
  
  /* Status Colors */
  --crm-success: #10b981;        /* Success green */
  --crm-warning: #f59e0b;        /* Warning amber */
  --crm-error: #ef4444;          /* Error red */
  
  /* Neutral Colors */
  --crm-white: #ffffff;
  --crm-gray-50: #f8fafc;
  --crm-gray-100: #f1f5f9;
  --crm-gray-200: #e2e8f0;
  --crm-gray-300: #cbd5e1;
  --crm-gray-400: #94a3b8;
  --crm-gray-500: #64748b;
  --crm-gray-600: #475569;
  --crm-gray-700: #334155;
  --crm-gray-800: #1e293b;
  --crm-gray-900: #0f172a;
}
```

### Typography

- **Font Family**: Inter (Google Fonts)
- **Font Weights**: 300, 400, 500, 600, 700
- **Font Sizes**: 0.75rem to 1.875rem (responsive scale)

### Spacing System

- **Base Unit**: 0.25rem (4px)
- **Scale**: 1, 2, 3, 4, 5, 6, 8, 10, 12 (multiples of base unit)

## Theme Features

### Login Theme

#### Visual Design
- **Modern Card Layout**: Centered card with subtle shadow and rounded corners
- **Gradient Background**: Professional blue gradient background
- **Responsive Design**: Mobile-first approach with breakpoints
- **Brand Integration**: Company logo and colors throughout

#### User Experience
- **Auto-focus**: First input field automatically focused
- **Loading States**: Visual feedback during form submission
- **Error Handling**: Clear, contextual error messages
- **Social Login**: Styled buttons for external identity providers
- **Remember Me**: Checkbox with proper styling

#### Accessibility
- **WCAG 2.1 AA Compliant**: Proper contrast ratios and focus indicators
- **Screen Reader Support**: Semantic HTML and ARIA labels
- **Keyboard Navigation**: Full keyboard accessibility
- **High Contrast Mode**: Support for high contrast preferences
- **Reduced Motion**: Respects user's motion preferences

### Admin Theme

#### Customizations
- **Header Branding**: Custom logo and colors in navigation
- **Sidebar Styling**: Consistent with brand colors
- **Button Styling**: Primary buttons use brand colors
- **Table Styling**: Alternating row colors for better readability

### Account Theme

#### Features
- **Profile Management**: Styled user profile pages
- **Security Settings**: Two-factor authentication setup
- **Session Management**: Active session display
- **Password Change**: Secure password update forms

### Email Theme

#### Templates
- **Responsive HTML**: Mobile-friendly email layouts
- **Brand Consistency**: Company colors and logo
- **Professional Design**: Clean, modern email templates
- **Multi-language**: Support for English and Vietnamese

#### Available Templates
- **Email Verification**: Welcome and verification emails
- **Password Reset**: Secure password reset instructions
- **Account Updates**: Notification of account changes
- **Security Alerts**: Login and security notifications

## Security Policies

### Password Policy

Comprehensive password requirements:

```
length(8) and digits(1) and lowerCase(1) and upperCase(1) and specialChars(1) and notUsername and notEmail and passwordHistory(5) and forceExpiredPasswordChange(365)
```

**Requirements:**
- Minimum 8 characters
- At least 1 digit
- At least 1 lowercase letter
- At least 1 uppercase letter
- At least 1 special character
- Cannot be username or email
- Cannot match last 5 passwords
- Must be changed every 365 days

### Two-Factor Authentication (2FA)

#### TOTP Configuration
- **Algorithm**: HmacSHA1
- **Code Length**: 6 digits
- **Time Window**: 30 seconds
- **Look-ahead Window**: 1 period

#### Supported Authenticator Apps
- Google Authenticator
- Microsoft Authenticator
- FreeOTP
- Authy
- Any TOTP-compatible app

#### WebAuthn (FIDO2) Support
- **Security Keys**: YubiKey, SoloKey, etc.
- **Platform Authenticators**: TouchID, FaceID, Windows Hello
- **Signature Algorithms**: ES256, RS256

### Brute Force Protection

**Configuration:**
- **Max Failures**: 5 attempts
- **Wait Increment**: 60 seconds
- **Max Wait Time**: 900 seconds (15 minutes)
- **Quick Login Check**: 1 second
- **Permanent Lockout**: Disabled (temporary lockout only)

### Session Management

**Timeouts:**
- **SSO Session Idle**: 30 minutes
- **SSO Session Max**: 10 hours
- **Access Token Lifespan**: 5 minutes
- **Login Timeout**: 30 minutes
- **Offline Session**: 30 days

## Internationalization

### Supported Languages
- **English (en)**: Default language
- **Vietnamese (vi)**: Full translation support

### Message Files
- `messages_en.properties`: English messages
- `messages_vi.properties`: Vietnamese messages

### Adding New Languages

1. Create new message file: `messages_{locale}.properties`
2. Translate all message keys
3. Update `theme.properties`: Add locale to `locales` property
4. Update realm configuration to include new locale

## Customization Guide

### Changing Colors

1. **Update CSS Variables** in `crm-custom.css`:
   ```css
   :root {
     --crm-primary: #your-color;
     --crm-primary-dark: #your-darker-color;
   }
   ```

2. **Rebuild Theme**: Restart Keycloak to apply changes

### Adding Custom Logo

1. **Replace Logo File**: Update `resources/img/logo.svg`
2. **Update Properties**: Modify `crm.company.logo` in `theme.properties`
3. **Adjust Sizing**: Update CSS if needed for different logo dimensions

### Modifying Templates

1. **Edit FreeMarker Templates**: Modify `.ftl` files
2. **Test Changes**: Use Keycloak's theme development mode
3. **Validate HTML**: Ensure proper HTML structure and accessibility

### Custom CSS Classes

Available CSS classes for customization:

```css
/* Form Elements */
.form-control          /* Input fields */
.btn-primary          /* Primary buttons */
.btn-secondary        /* Secondary buttons */

/* Layout */
.card-pf              /* Main card container */
.login-pf-header      /* Header section */
.login-pf-footer      /* Footer section */

/* Messages */
.alert-error          /* Error messages */
.alert-warning        /* Warning messages */
.alert-success        /* Success messages */
.alert-info           /* Info messages */

/* Social Login */
.kc-social-providers  /* Social login container */
.kc-social-provider-name /* Social login buttons */
```

## Development Workflow

### Local Development

1. **Enable Theme Development Mode**:
   ```bash
   # Add to Keycloak startup
   --spi-theme-static-max-age=-1
   --spi-theme-cache-themes=false
   --spi-theme-cache-templates=false
   ```

2. **Make Changes**: Edit theme files directly
3. **Refresh Browser**: Changes appear immediately
4. **Test Thoroughly**: Verify all pages and flows

### Testing Checklist

#### Visual Testing
- [ ] Login page renders correctly
- [ ] Admin console uses custom theme
- [ ] Account management pages styled
- [ ] Email templates formatted properly
- [ ] Mobile responsiveness works
- [ ] Dark mode support (if enabled)

#### Functional Testing
- [ ] Form submission works
- [ ] Error messages display correctly
- [ ] Social login buttons function
- [ ] Language switching works
- [ ] Accessibility features work
- [ ] Loading states appear

#### Security Testing
- [ ] Password policy enforced
- [ ] 2FA setup works
- [ ] Brute force protection active
- [ ] Session timeouts work
- [ ] Account lockout functions

### Deployment

1. **Build Theme**: Include in Keycloak Docker image
2. **Configure Realm**: Set theme in realm settings
3. **Test Production**: Verify all functionality
4. **Monitor**: Check logs for theme-related errors

## Troubleshooting

### Common Issues

#### Theme Not Loading
```bash
# Check theme directory structure
ls -la /opt/keycloak/themes/crm-theme/

# Verify theme.properties files exist
find /opt/keycloak/themes/crm-theme/ -name "theme.properties"

# Check Keycloak logs
docker logs mini-crm-keycloak | grep -i theme
```

#### CSS Not Applied
```bash
# Clear browser cache
# Check CSS file paths in theme.properties
# Verify CSS syntax is valid
# Check for conflicting styles
```

#### Messages Not Translated
```bash
# Verify message files exist
# Check locale configuration in realm
# Ensure message keys match template usage
# Validate properties file syntax
```

#### 2FA Not Working
```bash
# Check OTP policy configuration
# Verify authenticator app time sync
# Test with multiple authenticator apps
# Check user's 2FA setup in account console
```

### Debug Mode

Enable debug logging for themes:

```bash
# Add to Keycloak configuration
--log-level=DEBUG
--log-console-format="%d{yyyy-MM-dd HH:mm:ss,SSS} %-5p [%c] (%t) %s%e%n"
```

### Performance Optimization

#### CSS Optimization
- Minimize CSS files
- Use CSS compression
- Optimize images (SVG preferred)
- Enable browser caching

#### Template Optimization
- Minimize FreeMarker template complexity
- Cache template fragments where possible
- Optimize image sizes and formats

## Security Considerations

### Theme Security
- **Input Validation**: Sanitize all user inputs in templates
- **XSS Prevention**: Use proper escaping in FreeMarker templates
- **CSRF Protection**: Ensure forms include CSRF tokens
- **Content Security Policy**: Configure appropriate CSP headers

### Password Security
- **Strong Policies**: Enforce comprehensive password requirements
- **Regular Updates**: Force periodic password changes
- **History Tracking**: Prevent password reuse
- **Breach Detection**: Monitor for compromised passwords

### Session Security
- **Secure Cookies**: Use secure and HttpOnly flags
- **Session Fixation**: Regenerate session IDs on login
- **Timeout Management**: Implement appropriate timeouts
- **Concurrent Sessions**: Limit concurrent user sessions

## Compliance

### GDPR Compliance
- **Data Minimization**: Collect only necessary user data
- **Consent Management**: Implement proper consent flows
- **Data Portability**: Provide user data export
- **Right to Erasure**: Support account deletion

### Accessibility Compliance
- **WCAG 2.1 AA**: Meet accessibility guidelines
- **Screen Readers**: Support assistive technologies
- **Keyboard Navigation**: Full keyboard accessibility
- **Color Contrast**: Maintain proper contrast ratios

### Security Standards
- **OWASP**: Follow OWASP security guidelines
- **NIST**: Implement NIST cybersecurity framework
- **ISO 27001**: Align with information security standards

## Maintenance

### Regular Tasks
- **Theme Updates**: Keep themes updated with Keycloak versions
- **Security Patches**: Apply security updates promptly
- **Performance Monitoring**: Monitor theme performance
- **User Feedback**: Collect and address user feedback

### Monitoring
- **Error Tracking**: Monitor theme-related errors
- **Performance Metrics**: Track page load times
- **User Analytics**: Analyze user behavior and flows
- **Security Events**: Monitor authentication events

### Backup and Recovery
- **Theme Backup**: Regular backup of theme files
- **Configuration Backup**: Export realm configurations
- **Testing Procedures**: Regular disaster recovery testing
- **Documentation**: Maintain up-to-date documentation

## Support

### Resources
- **Keycloak Documentation**: https://www.keycloak.org/documentation
- **FreeMarker Documentation**: https://freemarker.apache.org/docs/
- **Theme Development Guide**: Keycloak server development guide
- **Community Forums**: Keycloak community support

### Contact Information
- **Technical Support**: it-support@company.com
- **Theme Issues**: Report via internal ticketing system
- **Security Concerns**: security@company.com
- **Accessibility Issues**: accessibility@company.com