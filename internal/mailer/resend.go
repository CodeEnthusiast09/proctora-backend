package mailer

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	resend "github.com/resend/resend-go/v2"
)

// ResendMailer sends transactional emails via the Resend API.
type ResendMailer struct {
	client *resend.Client
	from   string
}

func NewResendMailer(apiKey, from string) *ResendMailer {
	return &ResendMailer{
		client: resend.NewClient(apiKey),
		from:   from,
	}
}

func (m *ResendMailer) send(to, subject, templateName string, data any) error {
	html, err := renderTemplate(templateName, data)
	if err != nil {
		return fmt.Errorf("render %s: %w", templateName, err)
	}
	_, err = m.client.Emails.Send(&resend.SendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	})
	if err != nil {
		return fmt.Errorf("resend send %s: %w", templateName, err)
	}
	return nil
}

func (m *ResendMailer) SendInvite(to, firstName, inviteLink string) error {
	return m.send(to, "You've been invited to Proctura", "invite.html",
		inviteData{FirstName: firstName, InviteLink: inviteLink})
}

func (m *ResendMailer) SendPasswordReset(to, firstName, resetLink string) error {
	return m.send(to, "Reset your Proctura password", "reset_password.html",
		resetData{FirstName: firstName, ResetLink: resetLink})
}

func (m *ResendMailer) SendLoginNotification(to, firstName, loginTime, ip, location string) error {
	return m.send(to, "New login to your Proctura account", "login_notification.html",
		loginNotificationData{FirstName: firstName, LoginTime: loginTime, IP: ip, Location: location})
}

// LookupLocation attempts to resolve an IP address to "City, Country".
// Falls back to "Unknown location" on any error.
func LookupLocation(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "Unknown location"
	}
	if parsed.IsLoopback() || parsed.IsPrivate() {
		return "Local network"
	}

	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://ip-api.com/json/" + parsed.String() + "?fields=city,country,status")
	if err != nil {
		return "Unknown location"
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "Unknown location"
	}

	var result struct {
		Status  string `json:"status"`
		City    string `json:"city"`
		Country string `json:"country"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Status != "success" {
		return "Unknown location"
	}

	switch {
	case result.City != "" && result.Country != "":
		return result.City + ", " + result.Country
	case result.City != "":
		return result.City
	default:
		return "Unknown location"
	}
}
