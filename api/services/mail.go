package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github/johnelipse/orderflow/config"
)

func titleRole(role string) string {
	role = strings.TrimSpace(strings.ReplaceAll(role, "_", " "))
	if role == "" {
		return "Member"
	}
	parts := strings.Fields(role)
	for i, p := range parts {
		if len(p) == 1 {
			parts[i] = strings.ToUpper(p)
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
	}
	return strings.Join(parts, " ")
}

type resendEmailRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

type resendErrorResponse struct {
	Message string `json:"message"`
	Name    string `json:"name"`
}

func SendInvitationEmail(ctx context.Context, cfg *config.Config, toEmail, tenantName, role, inviterName, token string) error {
	if strings.TrimSpace(cfg.ResendAPIKey) == "" {
		return fmt.Errorf("RESEND_API_KEY is not configured")
	}

	from := strings.TrimSpace(cfg.MailFromEmail)
	if from == "" {
		from = "onboarding@resend.dev"
	}
	fromName := strings.TrimSpace(cfg.MailFromName)
	if fromName == "" {
		fromName = "OrderFlow"
	}
	fromHeader := fmt.Sprintf("%s <%s>", fromName, from)

	appURL := strings.TrimRight(strings.TrimSpace(cfg.AppURL), "/")
	if appURL == "" {
		appURL = "http://localhost:3000"
	}
	q := url.Values{}
	q.Set("token", token)
	q.Set("email", toEmail)
	acceptURL := fmt.Sprintf("%s/accept-invitation?%s", appURL, q.Encode())

	safeTenant := html.EscapeString(tenantName)
	safeRole := html.EscapeString(titleRole(role))
	safeInviter := html.EscapeString(inviterName)
	if safeInviter == "" {
		safeInviter = "A team member"
	}
	safeAcceptURL := html.EscapeString(acceptURL)
	subject := fmt.Sprintf("You've been invited to join %s on OrderFlow", tenantName)

	text := fmt.Sprintf(
		"%s invited you to join %s on OrderFlow as %s.\n\nAccept your invitation: %s\n\nIf you don't have an account yet, create one with this email address and you'll be added automatically after signing in.\n\nThis invitation expires in 7 days.",
		inviterName, tenantName, role, acceptURL,
	)

	htmlBody := fmt.Sprintf(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>%s</title>
  </head>
  <body style="margin:0;padding:0;background-color:#f4f6f8;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#1f2a2e;">
    <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#f4f6f8;padding:32px 16px;">
      <tr>
        <td align="center">
          <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:600px;background-color:#ffffff;border:1px solid #e5e9ec;border-radius:16px;overflow:hidden;">
            <tr>
              <td style="padding:28px 32px 20px 32px;border-bottom:1px solid #edf0f2;">
                <div style="display:inline-block;background-color:#2f6f62;color:#ffffff;font-size:14px;font-weight:700;line-height:1;padding:10px 12px;border-radius:10px;">OF</div>
                <p style="margin:16px 0 0 0;font-size:12px;line-height:18px;color:#6b7a86;letter-spacing:0.08em;text-transform:uppercase;font-weight:600;">Workspace invitation</p>
                <h1 style="margin:10px 0 0 0;font-size:28px;line-height:36px;font-weight:700;color:#1f2a2e;">Join %s on OrderFlow</h1>
                <p style="margin:12px 0 0 0;font-size:15px;line-height:24px;color:#5f6f7b;">%s invited you to collaborate in the <strong style="color:#1f2a2e;">%s</strong> workspace.</p>
              </td>
            </tr>
            <tr>
              <td style="padding:24px 32px;">
                <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#f8faf9;border:1px solid #e6ecea;border-radius:12px;">
                  <tr>
                    <td style="padding:16px 18px;">
                      <p style="margin:0;font-size:12px;line-height:18px;color:#6b7a86;text-transform:uppercase;letter-spacing:0.06em;font-weight:600;">Role</p>
                      <p style="margin:6px 0 0 0;font-size:16px;line-height:24px;color:#1f2a2e;font-weight:600;">%s</p>
                    </td>
                  </tr>
                </table>

                <p style="margin:20px 0 0 0;font-size:15px;line-height:24px;color:#5f6f7b;">Accept the invitation to access this workspace. If you don’t have an OrderFlow account yet, create one using this email address and you’ll be added automatically after signing in.</p>

                <table role="presentation" cellspacing="0" cellpadding="0" style="margin:24px 0 8px 0;">
                  <tr>
                    <td align="center" style="border-radius:10px;background-color:#2f6f62;">
                      <a href="%s" target="_blank" style="display:inline-block;padding:14px 24px;font-size:14px;line-height:20px;font-weight:600;color:#ffffff;text-decoration:none;">Accept invitation</a>
                    </td>
                  </tr>
                </table>

                <p style="margin:18px 0 0 0;font-size:13px;line-height:20px;color:#6b7a86;">If the button doesn’t work, copy and paste this link into your browser:</p>
                <p style="margin:8px 0 0 0;font-size:13px;line-height:20px;word-break:break-all;"><a href="%s" style="color:#2f6f62;text-decoration:underline;">%s</a></p>
              </td>
            </tr>
            <tr>
              <td style="padding:18px 32px 28px 32px;border-top:1px solid #edf0f2;">
                <p style="margin:0;font-size:12px;line-height:18px;color:#7b8792;">This invitation expires in 7 days. If you weren’t expecting this email, you can safely ignore it.</p>
                <p style="margin:10px 0 0 0;font-size:12px;line-height:18px;color:#7b8792;">© %d OrderFlow</p>
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`, subject, safeTenant, safeInviter, safeTenant, safeRole, safeAcceptURL, safeAcceptURL, safeAcceptURL, time.Now().Year())

	payload := resendEmailRequest{
		From:    fromHeader,
		To:      []string{toEmail},
		Subject: subject,
		HTML:    htmlBody,
		Text:    text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal email payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create resend request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.ResendAPIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send resend request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}

	var errBody resendErrorResponse
	_ = json.NewDecoder(res.Body).Decode(&errBody)
	if errBody.Message != "" {
		return fmt.Errorf("resend error: %s", errBody.Message)
	}
	return fmt.Errorf("resend error: status %d", res.StatusCode)
}
