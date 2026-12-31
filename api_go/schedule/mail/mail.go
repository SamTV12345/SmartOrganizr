// Package mail writes the mails about events.
package mail

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	// The image of the server has no time zones.
	_ "time/tzdata"

	"api_go/platform/mail"
	"api_go/schedule/domain"
)

type Mailer struct {
	sender  mail.Sender
	baseURL string
}

func New(sender mail.Sender, baseURL string) Mailer {
	return Mailer{sender, strings.TrimRight(baseURL, "/")}
}

var weekdays = []string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// germanTime is the time in Berlin.
func germanTime(t time.Time) string {
	if berlin, err := time.LoadLocation("Europe/Berlin"); err == nil {
		t = t.In(berlin)
	}
	return fmt.Sprintf("%s, %s um %s Uhr", weekdays[t.Weekday()], t.Format("02.01.2006"), t.Format("15:04"))
}

func details(event domain.Event) string {
	text := fmt.Sprintf(`<p style="font-size: 18px;"><strong>%s</strong><br/>%s`, mail.Escape(event.Title), germanTime(event.Start))
	if strings.TrimSpace(event.Location) != "" {
		text += "<br/>Ort: " + mail.Escape(event.Location)
	}
	return text + "</p>"
}

func (m Mailer) SendReminder(_ context.Context, to domain.Member, club string, event domain.Event) error {
	err := m.sender.Send(to.Email, "Bitte zu- oder absagen: "+event.Title, Reminder(to.Name, club, event, m.baseURL+"/ui/dashboard"))
	if errors.Is(err, mail.ErrDisabled) {
		return nil
	}
	return err
}

// Reminder is the text of the mail.
func Reminder(name, club string, event domain.Event, url string) string {
	return mail.Page{
		Title: club,
		Body: "<p>" + strings.TrimSpace("Hallo "+mail.Escape(name)) + ",</p>\n<p>für den folgenden Termin fehlt noch deine Rückmeldung:</p>\n" +
			details(event) + "\n<p>Bitte sag kurz zu oder ab, damit die Planung steht.</p>",
		Button: "Jetzt antworten", URL: url,
		SmallPrint: "Du bekommst diese Erinnerung, weil dein Verein Erinnerungen für offene Zusagen eingeschaltet hat.",
	}.HTML()
}

func (m Mailer) SendRequest(_ context.Context, request domain.Request, club string, event domain.Event, token string) error {
	return m.sender.Send(request.Email, "Aushilfe gesucht: "+event.Title, Request(request, club, event, m.baseURL+"/ui/substitute/"+token))
}

func Request(request domain.Request, club string, event domain.Event, url string) string {
	note := ""
	if request.Message != "" {
		note = "\n<p>" + strings.ReplaceAll(mail.Escape(request.Message), "\n", "<br/>") + "</p>"
	}
	return mail.Page{
		Title: club,
		Body: fmt.Sprintf("<p>Hallo %s,</p>\n<p>kannst du bei uns aushelfen (%s)?</p>\n%s%s",
			mail.Escape(request.Name), mail.Escape(request.Instrument), details(event), note),
		Button: "Zu- oder absagen", URL: url,
		SmallPrint: "Der Link ist persönlich, bitte gib ihn nicht weiter. Du brauchst kein Konto.",
	}.HTML()
}
