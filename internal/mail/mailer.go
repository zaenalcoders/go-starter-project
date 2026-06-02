package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"path/filepath"

	"go-crud-app/config"
)

type Mailer struct{ Config config.Config }

func NewMailer(cfg config.Config) *Mailer { return &Mailer{Config: cfg} }

func (m *Mailer) SendTemplate(to, subject, templateName string, data map[string]any) error {
	path := filepath.Join("internal", "mail", "templates", templateName)
	tpl, err := template.ParseFiles(path)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if err := tpl.Execute(&body, data); err != nil {
		return err
	}

	from := m.Config.SMTPFrom
	headers := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n"
	msg := []byte(fmt.Sprintf("From: %s <%s>\nTo: %s\nSubject: %s\n%s\n%s", m.Config.SMTPFromName, from, to, subject, headers, body.String()))

	addr := fmt.Sprintf("%s:%d", m.Config.SMTPHost, m.Config.SMTPPort)
	var auth smtp.Auth
	if m.Config.SMTPUser != "" {
		auth = smtp.PlainAuth("", m.Config.SMTPUser, m.Config.SMTPPassword, m.Config.SMTPHost)
	}
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}
