// Package mail sends transactional emails with the wording of the Laravel app.
package mail

import (
	"bytes"
	"context"
	"html/template"
	netmail "net/mail"
	"strings"

	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/mail"

	"visual-commerce/app/support"
	resources "visual-commerce/resources/mail"
)

var layout = template.Must(template.New("message").Parse(resources.Template))

// Message is an email with one button.
type Message struct {
	To, Subject       string
	Before, After     []string
	Action, ActionURL string
}

func (m Message) Send(ctx context.Context) error {
	config := facades.Config()

	// The log mailer is for development: the text holds working links.
	if config.GetString("mail.mailer") == "log" {
		facades.Log().WithContext(ctx).Debug("Mail to " + m.To + "\n" + m.text())
		return nil
	}

	html, err := m.html()
	if err != nil {
		return err
	}

	sender := netmail.Address{Name: config.GetString("mail.from.name"), Address: config.GetString("mail.from.address")}
	email := mail.NewEmail()
	email.From, email.To, email.Subject = sender.String(), []string{m.To}, m.Subject
	email.HTML, email.Text = []byte(html), []byte(m.text())

	return Deliver(sender.Address, m.To, email)
}

func (m Message) html() (string, error) {
	var html bytes.Buffer
	err := layout.Execute(&html, struct {
		Message
		AppName, AppURL string
		Year            int
	}{m, facades.Config().GetString("app.name"), support.AppURL(), support.Now().Year()})

	return html.String(), err
}

func (m Message) text() string {
	parts := append([]string{m.Subject, "Hello!"}, m.Before...)
	parts = append(parts, m.Action+": "+m.ActionURL)
	parts = append(parts, m.After...)
	parts = append(parts, "Regards,\n"+facades.Config().GetString("app.name"))

	return strings.Join(parts, "\n\n")
}
