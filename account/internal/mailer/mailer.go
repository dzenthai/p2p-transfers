package mailer

import (
	"account/internal/config"
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log/slog"

	"github.com/resend/resend-go/v4"
)

//go:embed "templates"
var tmpl embed.FS

type Mailer struct {
	cfg    config.Config
	logger *slog.Logger
	client *resend.Client
}

func New(cfg config.Config, logger *slog.Logger) *Mailer {
	return &Mailer{
		cfg:    cfg,
		logger: logger,
		client: resend.NewClient(cfg.MailerAPIKey),
	}
}

func renderTemplate(tmplFile string, data any) (string, error) {

	ts, err := template.ParseFS(tmpl, fmt.Sprintf("templates/%s", tmplFile))
	if err != nil {
		return "", err
	}

	var html bytes.Buffer

	if err = ts.ExecuteTemplate(&html, "html", data); err != nil {
		return "", err
	}

	return html.String(), nil
}

func (m *Mailer) sendEmail(subject, html, recipient string, details ...string) error {

	if m.cfg.AppEnv != "prod" {
		m.logger.Info("mailer dev/stage mode", "subject", subject, "recipient", recipient, details)
		return nil
	}

	params := &resend.SendEmailRequest{
		To:      []string{recipient},
		From:    m.cfg.MailerSender,
		Subject: subject,
		Html:    html,
	}

	sent, err := m.client.Emails.Send(params)
	if err != nil {
		m.logger.Error("failed to send email", "err", err)
		return err
	}

	m.logger.Info("email sent", "id", sent.Id)

	return nil
}
