package mailer

import (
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
	logger *slog.Logger
	client *resend.Client
	sender string
}

func New(logger *slog.Logger, apiKey string, sender string) *Mailer {
	return &Mailer{
		logger: logger,
		client: resend.NewClient(apiKey),
		sender: sender,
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

func (m *Mailer) sendEmail(subject, html, recipient string) error {

	params := &resend.SendEmailRequest{
		To:      []string{recipient},
		From:    m.sender,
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
