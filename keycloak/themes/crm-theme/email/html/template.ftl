<#macro emailLayout>
<!DOCTYPE html>
<html lang="${locale}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>${msg("emailSubject")}</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            line-height: 1.6;
            color: #1e293b;
            margin: 0;
            padding: 0;
            background-color: #f8fafc;
        }
        
        .email-container {
            max-width: 600px;
            margin: 0 auto;
            background-color: #ffffff;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        }
        
        .email-header {
            background-color: #2563eb;
            color: white;
            padding: 30px;
            text-align: center;
        }
        
        .email-header img {
            height: 48px;
            width: auto;
            margin-bottom: 16px;
        }
        
        .email-header h1 {
            margin: 0;
            font-size: 24px;
            font-weight: 600;
        }
        
        .email-body {
            padding: 40px 30px;
        }
        
        .email-body h2 {
            color: #1e293b;
            font-size: 20px;
            font-weight: 600;
            margin-top: 0;
            margin-bottom: 20px;
        }
        
        .email-body p {
            margin-bottom: 16px;
            color: #475569;
        }
        
        .email-footer {
            background-color: #f1f5f9;
            padding: 30px;
            text-align: center;
            border-top: 1px solid #e2e8f0;
        }
        
        .email-footer p {
            margin: 0;
            color: #64748b;
            font-size: 14px;
        }
        
        .email-footer a {
            color: #2563eb;
            text-decoration: none;
        }
        
        .button {
            display: inline-block;
            background-color: #2563eb;
            color: white;
            padding: 12px 24px;
            text-decoration: none;
            border-radius: 6px;
            font-weight: 500;
            margin: 20px 0;
        }
        
        .button:hover {
            background-color: #1d4ed8;
        }
        
        @media (max-width: 600px) {
            .email-container {
                margin: 0;
                border-radius: 0;
            }
            
            .email-header,
            .email-body,
            .email-footer {
                padding: 20px;
            }
        }
    </style>
</head>
<body>
    <div class="email-container">
        <div class="email-header">
            <#if properties['crm.company.logo']?has_content>
                <img src="${properties['crm.company.logo']}" alt="${properties['crm.company.name']!'Mini CRM/CDP Platform'}" />
            </#if>
            <h1>${properties['crm.company.name']!'Mini CRM/CDP Platform'}</h1>
        </div>
        
        <div class="email-body">
            <#nested>
        </div>
        
        <div class="email-footer">
            <p>
                <strong>${properties['crm.company.name']!'Mini CRM/CDP Platform'}</strong><br>
                <#if properties['crm.support.email']?has_content>
                    <a href="mailto:${properties['crm.support.email']}">${properties['crm.support.email']}</a>
                </#if>
                <#if properties['crm.support.phone']?has_content>
                    | <a href="tel:${properties['crm.support.phone']}">${properties['crm.support.phone']}</a>
                </#if>
            </p>
            <p style="margin-top: 16px;">
                <#if properties['crm.company.url']?has_content>
                    <a href="${properties['crm.company.url']}">${msg("visitWebsite")}</a> |
                </#if>
                <a href="#">${msg("privacyPolicy")}</a> |
                <a href="#">${msg("unsubscribe")}</a>
            </p>
            <p style="margin-top: 16px; font-size: 12px;">
                &copy; ${.now?string('yyyy')} ${properties['crm.company.name']!'Mini CRM/CDP Platform'}. ${msg("allRightsReserved")}
            </p>
        </div>
    </div>
</body>
</html>
</#macro>