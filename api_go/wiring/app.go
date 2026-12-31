// Package wiring puts the contexts together: it is the only place that knows all of them.
// What one context needs from another is adapted here, so that they do not know each other.
package wiring

import (
	"database/sql"
	"time"

	"api_go/assistant/provider"
	"api_go/config"
	"api_go/controllers"
	"api_go/messaging/webpush"
	"api_go/platform/mail"
	"api_go/sheets/domain"
	"api_go/sheets/recognition"

	"go.uber.org/zap"
)

// Outside is what tests replace: networks and other servers.
type Outside struct {
	// Notes and Text read photos. Either is nil if this server has no networks for it.
	Notes domain.NoteReader
	Text  domain.TextReader
	// Push delivers to devices. nil is the real thing.
	Push webpush.Client
	// Mail delivers mails. nil is the server from the configuration.
	Mail mail.Sender
}

// NewOutside loads the networks in a directory.
func NewOutside(models string, log *zap.SugaredLogger) Outside {
	outside := Outside{Notes: recognition.NewNoteReader(models), Text: recognition.NewTextReader(models)}
	if outside.Notes != nil && recognition.Slow() {
		log.Warn("reading sheet music takes ten times as long as it could: this CPU or virtual machine has no AVX2 and FMA (Proxmox: CPU type \"host\")")
	}
	return outside
}

// App has the HTTP side of every context.
type App struct {
	Identity  controllers.Identity
	Clubs     controllers.Clubs
	Messaging controllers.Messaging
	Library   controllers.Library
	Archive   controllers.Archive
	Schedule  controllers.Schedule
	Sheets    controllers.Sheets
	Assistant controllers.Assistant
}

func New(db *sql.DB, outside Outside, config config.AppConfig, log *zap.SugaredLogger) App {
	baseURL := config.App.URL
	users := newUsers(db, config.SSO)
	sender := outside.Mail
	if sender == nil {
		sender = mail.NewSMTP(mail.Config{
			Enabled: config.SMTP.Enabled, Host: config.SMTP.Host, Port: config.SMTP.Port,
			Username: config.SMTP.Username, Password: config.SMTP.Password, From: config.SMTP.FromAddress,
		})
	}
	model := provider.New(config.AI.BaseURL, config.AI.Token, config.AI.Model)

	var members messagingClubs
	messaging, news := newMessaging(db, users, &members, outside.Push, baseURL, config.SMTP.FromAddress, log)
	clubs := newClubs(db, users, clubNews{news}, sender, baseURL, log)
	members.clubs = clubs

	scores := newArchive(db, clubs)
	var owner sheetLibrary
	sheets := newSheets(db, outside, &owner, scores, log)
	library := newLibrary(db, users, sheets.Pages, model, baseURL)
	owner.library = library.Library
	sheets.SendNote = library.SendNote

	return App{
		Identity:  controllers.Identity{Users: users, BaseURL: baseURL},
		Clubs:     clubs,
		Messaging: messaging,
		Library:   library,
		Archive:   controllers.Archive{Scores: scores, Notes: sheets.Notes},
		Schedule: newSchedule(db, scheduleNeeds{
			users: users, clubs: clubs, library: library.Library, archive: scores, news: news, sender: sender, baseURL: baseURL, log: log,
		}),
		Sheets:    sheets,
		Assistant: newAssistant(db, model, library.Library, log),
	}
}

const (
	remindEvery   = 15 * time.Minute
	calendarEvery = time.Hour
)

// Start does what the server does by itself.
func (a App) Start() {
	a.Schedule.Reminders.Every(remindEvery)
	a.Schedule.Appointments.Every(calendarEvery)
}
