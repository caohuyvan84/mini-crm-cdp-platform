<#import "template.ftl" as layout>
<@layout.emailLayout>
    <h2>${msg("emailVerificationSubject")}</h2>
    
    <p>${msg("emailVerificationBodyHtml",link, linkExpiration, realmName, linkExpirationFormatter(linkExpiration))?no_esc}</p>
    
    <div style="margin: 30px 0; text-align: center;">
        <a href="${link}" style="background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; display: inline-block; font-weight: 500;">
            ${msg("emailVerificationLinkText")}
        </a>
    </div>
    
    <p style="color: #64748b; font-size: 14px;">
        ${msg("emailVerificationLinkExplanation")}
    </p>
    
    <p style="color: #64748b; font-size: 14px;">
        ${msg("emailVerificationIgnore")}
    </p>
</@layout.emailLayout>