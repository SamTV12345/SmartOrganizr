// Package mail sends mails. What they say is up to the contexts.
package mail

import (
	"errors"
	"fmt"
	"html"
	"mime"
	"net/smtp"
	"strings"
)

// ErrDisabled says that this server cannot send mails.
var ErrDisabled = errors.New("mail is not configured")

type Config struct {
	Enabled            bool
	Host               string
	Port               int
	Username, Password string
	From               string
}

// Sender delivers a mail in HTML.
type Sender interface {
	Send(to, subject, body string) error
}

// SMTP hands mails to a mail server.
type SMTP struct{ config Config }

func NewSMTP(config Config) SMTP { return SMTP{config} }

func (s SMTP) enabled() bool { return s.config.Enabled && s.config.Host != "" }

func (s SMTP) Send(to, subject, body string) error {
	if !s.enabled() {
		return ErrDisabled
	}
	if strings.ContainsAny(to, "\r\n") {
		return errors.New("invalid mail address")
	}
	message := "MIME-version: 1.0;\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\";\r\n" +
		"From: " + s.config.From + "\r\n" +
		"To: " + to + "\r\n" +
		// The encoding also takes the line breaks out of names people chose.
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n\r\n" + body
	var auth smtp.Auth
	if strings.TrimSpace(s.config.Username+s.config.Password) != "" {
		auth = smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)
	}
	return smtp.SendMail(fmt.Sprintf("%s:%d", s.config.Host, s.config.Port), auth, s.config.From, []string{to}, []byte(message))
}

// Page is a mail with a title, some text, one button and small print.
type Page struct {
	Title string // plain text
	Body  string // HTML: whoever fills it escapes what people wrote, see Escape
	// Button leads to URL.
	Button, URL string
	SmallPrint  string // HTML
}

func Escape(text string) string { return html.EscapeString(strings.TrimSpace(text)) }

func (p Page) HTML() string {
	return fmt.Sprintf(`
<html>
  <body style="font-family: Arial, sans-serif; background: #f4f7fb; padding: 24px;">
    <div style="max-width: 640px; margin: 0 auto; background: #ffffff; border: 1px solid #d5dee8; border-radius: 12px; overflow: hidden;">
      <div style="background: #0d5777; color: #ffffff; padding: 16px 20px; font-size: 20px; font-weight: 700;">
        %s
      </div>
      <div style="padding: 24px 20px; color: #1f2937; line-height: 1.6;">
        %s
        <p style="margin: 24px 0;">
          <a href="%s" style="background: #0d5777; color: #ffffff; text-decoration: none; padding: 12px 18px; border-radius: 8px; display: inline-block; font-weight: 600;">
            %s
          </a>
        </p>
        <p style="font-size: 13px; color: #64748b;">%s</p>
      </div>
    </div>
  </body>
</html>`, Escape(p.Title), p.Body, html.EscapeString(p.URL), Escape(p.Button), p.SmallPrint)
}
