package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// fakeMail keeps mails instead of sending them.
type fakeMail struct {
	mu     sync.Mutex
	to     []string
	bodies []string
}

func (f *fakeMail) Send(to, _, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.to, f.bodies = append(f.to, to), append(f.bodies, body)
	return nil
}

// catchMail makes the next SetupTest keep its mails.
func catchMail(t *testing.T) *fakeMail {
	t.Helper()
	sent := &fakeMail{}
	outside.Mail = sent
	t.Cleanup(func() { outside.Mail = nil })
	return sent
}

func putReminderSettings(t *testing.T, app *fiber.App, clubID, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("PUT", "http://localhost/api/v1/clubs/"+clubID+"/reminder-settings", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("put reminder settings: %v", err)
	}
	return res
}

func remindNow(t *testing.T, app *fiber.App, clubID, eventID string) int {
	t.Helper()
	res := doRequest(t, app, "POST", "http://localhost/api/v1/clubs/"+clubID+"/events/"+eventID+"/remind")
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("remind: expected 200, got %d: %s", res.StatusCode, string(raw))
	}
	var out struct {
		Sent int `json:"sent"`
	}
	_ = json.Unmarshal(raw, &out)
	return out.Sent
}

func respond(t *testing.T, eventID, userID, status string) {
	t.Helper()
	giveAnswer(t, eventID, userID, status, "")
}

func absentAroundNow(t *testing.T, clubID, userID string) {
	t.Helper()
	today := time.Now().UTC().Truncate(24 * time.Hour)
	execSQL(t, "INSERT INTO club_absence (id, club_id, user_id, start_date, end_date) VALUES (?, ?, ?, ?, ?)", uuid.NewString(), clubID, userID, today, today.Add(5*24*time.Hour))
}

func TestReminderSettings(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)

	res := doRequest(t, app, "GET", "http://localhost/api/v1/clubs/"+clubID+"/reminder-settings")
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(raw) != `{"hoursBefore":null}` {
		t.Fatalf("default must be off, got %d %s", res.StatusCode, string(raw))
	}
	res = putReminderSettings(t, app, clubID, `{"hoursBefore":48}`)
	raw, _ = io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(raw) != `{"hoursBefore":48}` {
		t.Fatalf("enable: %d %s", res.StatusCode, string(raw))
	}
	if res := putReminderSettings(t, app, clubID, `{"hoursBefore":0}`); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("0 hours: expected 400, got %d", res.StatusCode)
	}
	if res := putReminderSettings(t, app, clubID, `{"hoursBefore":null}`); res.StatusCode != http.StatusOK {
		t.Fatalf("disable: expected 200, got %d", res.StatusCode)
	}

	demoteTestUserToMember(t, app, clubID, "reminder-boss")
	if res := putReminderSettings(t, app, clubID, `{"hoursBefore":24}`); res.StatusCode != http.StatusForbidden {
		t.Fatalf("member: expected 403, got %d", res.StatusCode)
	}
}

func TestRemindNowSkipsAnsweredAndAbsentMembers(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Generalprobe")
	seedClubMember(t, clubID, "rem-open", "MITGLIED")
	seedClubMember(t, clubID, "rem-yes", "MITGLIED")
	seedClubMember(t, clubID, "rem-absent", "MITGLIED")
	respond(t, eventID, "rem-yes", "YES")
	absentAroundNow(t, clubID, "rem-absent")

	// Open: the test user (leader, no answer) and rem-open.
	if n := remindNow(t, app, clubID, eventID); n != 2 {
		t.Fatalf("expected 2 reminders, got %d", n)
	}
	// Cooldown: pressing again right away reminds nobody.
	if n := remindNow(t, app, clubID, eventID); n != 0 {
		t.Fatalf("expected cooldown, got %d", n)
	}
}

func TestRemindNowRespectsSectionEvents(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	brass := createSection(t, app, clubID, "Blech")
	seedClubMember(t, clubID, "rem-brass", "MITGLIED")
	seedClubMember(t, clubID, "rem-wood", "MITGLIED")
	assignSection(t, app, clubID, "rem-brass", &brass, false, http.StatusNoContent)
	eventID := createSectionEvent(t, app, clubID, "Registerprobe Blech", brass)

	if n := remindNow(t, app, clubID, eventID); n != 1 {
		t.Fatalf("only the brass member should be reminded, got %d", n)
	}
}

func TestAutomaticRemindersOncePerMemberWithinWindow(t *testing.T) {
	mails := catchMail(t)
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert") // starts in 48 h
	seedClubMember(t, clubID, "auto-a", "MITGLIED")
	seedClubMember(t, clubID, "auto-b", "MITGLIED")
	if _, err := testDB.Exec("UPDATE user SET email = CONCAT(id, '@example.org') WHERE id IN ('auto-a', 'auto-b')"); err != nil {
		t.Fatalf("set emails: %v", err)
	}
	respond(t, eventID, "auto-b", "NO")

	reminders := testApp.Schedule.Reminders
	now := time.Now().UTC()

	// Off by default: nothing happens.
	if n, err := reminders.RunDue(t.Context(), now); err != nil || n != 0 {
		t.Fatalf("disabled: n=%d err=%v", n, err)
	}

	putReminderSettings(t, app, clubID, `{"hoursBefore":72}`)
	// 30 h earlier the event is 78 h away — outside the 72 h window.
	if n, _ := reminders.RunDue(t.Context(), now.Add(-30*time.Hour)); n != 0 {
		t.Fatalf("outside window: expected 0, got %d", n)
	}
	n, err := reminders.RunDue(t.Context(), now)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	// auto-a and the test user are open; auto-b said no.
	if n != 2 {
		t.Fatalf("expected 2 reminders, got %d", n)
	}
	sort.Strings(mails.to)
	if len(mails.to) < 1 || mails.to[0] != "auto-a@example.org" {
		t.Fatalf("expected a mail to auto-a, got %v", mails.to)
	}
	// The job never reminds the same member twice for one event.
	if n, _ := reminders.RunDue(t.Context(), now.Add(time.Hour)); n != 0 {
		t.Fatalf("second run: expected 0, got %d", n)
	}
	_ = eventID
}
