// Package mail writes the mails of a club.
package mail

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"api_go/platform/mail"
)

type Mailer struct {
	sender  mail.Sender
	baseURL string
}

func New(sender mail.Sender, baseURL string) Mailer {
	return Mailer{sender, strings.TrimSuffix(baseURL, "/")}
}

func (m Mailer) SendInvitation(_ context.Context, to, club, inviter, token string) error {
	err := m.sender.Send(to, "Einladung zu "+club, invitation(club, inviter, m.baseURL+"/ui/invite/"+token))
	if errors.Is(err, mail.ErrDisabled) {
		return nil
	}
	return err
}

func invitation(club, inviter, url string) string {
	if strings.TrimSpace(inviter) == "" {
		inviter = "Ein Vereinsmitglied"
	}
	return mail.Page{
		Title: "Einladung zu SmartOrganizr",
		Body: fmt.Sprintf(`<p>Hallo,</p>
        <p><strong>%s</strong> hat dich in den Verein <strong>%s</strong> eingeladen.</p>
        <p>Über den folgenden Link kannst du die Einladung ansehen und annehmen:</p>`, mail.Escape(inviter), mail.Escape(club)),
		Button: "Einladung öffnen", URL: url,
		SmallPrint: "Falls der Button nicht funktioniert, kopiere diesen Link in den Browser:<br/>" + mail.Escape(url),
	}.HTML()
}
