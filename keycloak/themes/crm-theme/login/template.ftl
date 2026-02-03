<#macro registrationLayout bodyClass="" displayInfo=false displayMessage=true displayRequiredFields=false>
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN"  "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" class="${properties.kcHtmlClass!}">

<head>
    <meta charset="utf-8">
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8" />
    <meta name="robots" content="noindex, nofollow">
    <meta name="viewport" content="width=device-width, initial-scale=1">

    <#if properties.meta?has_content>
        <#list properties.meta?split(' ') as meta>
            <meta name="${meta?split('==')[0]}" content="${meta?split('==')[1]}"/>
        </#list>
    </#if>
    
    <title>${msg("loginTitle",(realm.displayName!''))}</title>
    <link rel="icon" href="${url.resourcesPath}/img/favicon.ico" />
    
    <#if properties.stylesCommon?has_content>
        <#list properties.stylesCommon?split(' ') as style>
            <link href="${url.resourcesCommonPath}/${style}" rel="stylesheet" />
        </#list>
    </#if>
    <#if properties.styles?has_content>
        <#list properties.styles?split(' ') as style>
            <link href="${url.resourcesPath}/${style}" rel="stylesheet" />
        </#list>
    </#if>
    <#if properties.scripts?has_content>
        <#list properties.scripts?split(' ') as script>
            <script src="${url.resourcesPath}/${script}" type="text/javascript"></script>
        </#list>
    </#if>
    <#if scripts??>
        <#list scripts as script>
            <script src="${script}" type="text/javascript"></script>
        </#list>
    </#if>
    
    <!-- Custom CRM Styles -->
    <style>
        .kc-logo-text {
            display: flex;
            align-items: center;
            justify-content: center;
            margin-bottom: 2rem;
            font-size: 1.5rem;
            font-weight: 600;
            color: #1e293b;
        }
        
        .kc-logo-text img {
            height: 48px;
            width: auto;
            margin-right: 0.75rem;
        }
        
        .crm-support-info {
            text-align: center;
            margin-top: 2rem;
            padding-top: 1.5rem;
            border-top: 1px solid #e2e8f0;
            color: #64748b;
            font-size: 0.875rem;
        }
        
        .crm-support-info a {
            color: #2563eb;
            text-decoration: none;
        }
        
        .crm-support-info a:hover {
            text-decoration: underline;
        }
    </style>
</head>

<body class="${properties.kcBodyClass!}">
    <div class="${properties.kcLoginClass!}">
        <div id="kc-container" class="${properties.kcContainerClass!}">
            <div id="kc-container-wrapper" class="${properties.kcContainerWrapperClass!}">

                <div id="kc-header" class="${properties.kcHeaderClass!}">
                    <div id="kc-header-wrapper"
                         class="${properties.kcHeaderWrapperClass!}">
                        <div class="kc-logo-text">
                            <#if realm.displayNameHtml?has_content>
                                ${realm.displayNameHtml?no_esc}
                            <#elseif realm.displayName?has_content>
                                ${realm.displayName}
                            <#else>
                                <img src="${url.resourcesPath}/img/logo.png" alt="CRM Logo" />
                                <span>Mini CRM/CDP Platform</span>
                            </#if>
                        </div>
                    </div>
                </div>

                <div id="kc-content">
                    <div id="kc-content-wrapper">

                        <#-- App-initiated actions should not see warning messages about the need to complete the action -->
                        <#-- during login.                                                                               -->
                        <#if displayMessage && message?has_content && (message.type != 'warning' || !isAppInitiatedAction??)>
                            <div class="alert alert-${message.type}">
                                <#if message.type = 'success'><span class="${properties.kcFeedbackSuccessIcon!}"></span></#if>
                                <#if message.type = 'warning'><span class="${properties.kcFeedbackWarningIcon!}"></span></#if>
                                <#if message.type = 'error'><span class="${properties.kcFeedbackErrorIcon!}"></span></#if>
                                <#if message.type = 'info'><span class="${properties.kcFeedbackInfoIcon!}"></span></#if>
                                <span class="kc-feedback-text">${kcSanitize(message.summary)?no_esc}</span>
                            </div>
                        </#if>

                        <div id="kc-form">
                            <div id="kc-form-wrapper">
                                <#if realm.internationalizationEnabled  && locale.supported?size gt 1>
                                    <div class="${properties.kcLocaleMainClass!}" id="kc-locale">
                                        <div id="kc-locale-wrapper" class="${properties.kcLocaleWrapperClass!}">
                                            <div id="kc-locale-dropdown" class="${properties.kcLocaleDropDownClass!}">
                                                <a href="#" id="kc-current-locale-link">${locale.current}</a>
                                                <ul class="${properties.kcLocaleListClass!}">
                                                    <#list locale.supported as l>
                                                        <li class="${properties.kcLocaleListItemClass!}">
                                                            <a class="${properties.kcLocaleItemClass!}" href="${l.url}">${l.label}</a>
                                                        </li>
                                                    </#list>
                                                </ul>
                                            </div>
                                        </div>
                                    </div>
                                </#if>

                                <#if !(auth?has_content && auth.showUsername() && !auth.showResetCredentials())>
                                    <#if displayRequiredFields>
                                        <div class="${properties.kcContentWrapperClass!}">
                                            <div class="${properties.kcLabelWrapperClass!} subtitle">
                                                <span class="subtitle"><span class="required">*</span> ${msg("requiredFields")}</span>
                                            </div>
                                            <div class="col-md-10">
                                                <h1 id="kc-page-title"><#nested "header"></h1>
                                            </div>
                                        </div>
                                    <#else>
                                        <h1 id="kc-page-title"><#nested "header"></h1>
                                    </#if>
                                <#else>
                                    <#if displayRequiredFields>
                                        <div class="${properties.kcContentWrapperClass!}">
                                            <div class="${properties.kcLabelWrapperClass!} subtitle">
                                                <span class="subtitle"><span class="required">*</span> ${msg("requiredFields")}</span>
                                            </div>
                                            <div class="col-md-10">
                                                <#nested "show-username">
                                                <div id="kc-username" class="${properties.kcFormGroupClass!}">
                                                    <label id="kc-attempted-username">${auth.attemptedUsername}</label>
                                                    <a id="reset-login" href="${url.loginRestartFlowUrl}">
                                                        <div class="kc-login-tooltip">
                                                            <i class="${properties.kcResetFlowIcon!}"></i>
                                                            <span class="kc-tooltip-text">${msg("restartLoginTooltip")}</span>
                                                        </div>
                                                    </a>
                                                </div>
                                            </div>
                                        </div>
                                    <#else>
                                        <#nested "show-username">
                                        <div id="kc-username" class="${properties.kcFormGroupClass!}">
                                            <label id="kc-attempted-username">${auth.attemptedUsername}</label>
                                            <a id="reset-login" href="${url.loginRestartFlowUrl}">
                                                <div class="kc-login-tooltip">
                                                    <i class="${properties.kcResetFlowIcon!}"></i>
                                                    <span class="kc-tooltip-text">${msg("restartLoginTooltip")}</span>
                                                </div>
                                            </a>
                                        </div>
                                    </#if>
                                </#if>

                                <div id="kc-content">
                                    <div id="kc-content-wrapper">
                                        <#nested "form">

                                        <#if auth?has_content && auth.showTryAnotherWayLink()>
                                            <form id="kc-select-try-another-way-form" action="${url.loginAction}" method="post">
                                                <div class="${properties.kcFormGroupClass!}">
                                                    <input type="hidden" name="tryAnotherWay" value="on"/>
                                                    <a href="#" id="try-another-way"
                                                       onclick="document.forms['kc-select-try-another-way-form'].submit();return false;">${msg("doTryAnotherWay")}</a>
                                                </div>
                                            </form>
                                        </#if>

                                        <#nested "socialProviders">

                                        <#if displayInfo>
                                            <div id="kc-info" class="${properties.kcSignUpClass!}">
                                                <div id="kc-info-wrapper" class="${properties.kcInfoAreaWrapperClass!}">
                                                    <#nested "info">
                                                </div>
                                            </div>
                                        </#if>
                                    </div>
                                </div>
                            </div>
                        </div>
                        
                        <!-- CRM Support Information -->
                        <div class="crm-support-info">
                            <p>
                                ${msg("needHelp")} 
                                <a href="mailto:${properties['crm.support.email']!'support@company.com'}">${properties['crm.support.email']!'support@company.com'}</a>
                                <#if properties['crm.support.phone']?has_content>
                                    | <a href="tel:${properties['crm.support.phone']}">${properties['crm.support.phone']}</a>
                                </#if>
                            </p>
                            <p><small>&copy; ${.now?string('yyyy')} ${properties['crm.company.name']!'Mini CRM/CDP Platform'}. ${msg("allRightsReserved")}</small></p>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        // Add loading state to login button
        document.addEventListener('DOMContentLoaded', function() {
            const loginForm = document.getElementById('kc-form-login');
            const loginButton = document.getElementById('kc-login');
            
            if (loginForm && loginButton) {
                loginForm.addEventListener('submit', function() {
                    loginButton.classList.add('loading');
                    loginButton.disabled = true;
                });
            }
            
            // Auto-focus on first input field
            const firstInput = document.querySelector('input[type="text"], input[type="email"]');
            if (firstInput) {
                firstInput.focus();
            }
        });
    </script>
</body>
</html>
</#macro>