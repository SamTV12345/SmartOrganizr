package tests

import (
	"api_go/service"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestConductProgram(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "flutist", "MITGLIED")
	seedClubMember(t, clubID, "deputy", "CO_LEITER")
	eventID := createEvent(t, app, clubID, "Concert")
	putProgram(t, app, clubID, eventID, `{"entries":[{"title":"Overture"},{"title":"March"}]}`)
	program := getProgram(t, app, clubID, eventID)
	other := createEvent(t, app, clubID, "Rehearsal")

	hub, events, _ := newHubBackedServices(t)
	conducts := service.NewConductService(testQueries, &events)
	now := time.Now()
	conducts.SetClock(func() time.Time { return now })
	flutist, unsubscribe := hub.Subscribe("flutist")
	defer unsubscribe()
	lead := func(userID, entryID string) {
		t.Helper()
		if err := conducts.Lead(clubID, userID, eventID, entryID); err != nil {
			t.Fatalf("lead: %v", err)
		}
	}

	state, err := conducts.Get(clubID, "flutist", eventID)
	if err != nil || state.Active || state.MayConduct {
		t.Fatalf("before: %+v %v", state, err)
	}

	// The start carries the name of the event, turning pages does not.
	lead("12345", program[0].ID)
	if ev := expectEvent(t, flutist, "club_event_conducted"); ev.Preview != "Concert" || ev.EventID != eventID {
		t.Errorf("start: %+v", ev)
	}
	lead("12345", program[1].ID)
	if ev := expectEvent(t, flutist, "club_event_conducted"); ev.Preview != "" {
		t.Errorf("next piece: %+v", ev)
	}
	// A sign of life changes nothing for the others.
	lead("12345", program[1].ID)
	expectNoEvent(t, flutist)

	state, _ = conducts.Get(clubID, "flutist", eventID)
	if !state.Active || state.Mine || state.Name == "" || state.EntryID != program[1].ID {
		t.Errorf("member sees %+v", state)
	}
	if state, _ = conducts.Get(clubID, "12345", eventID); !state.Mine || !state.MayConduct {
		t.Errorf("conductor sees %+v", state)
	}
	if state, _ = conducts.Get(clubID, "12345", other); state.Active {
		t.Errorf("other event: %+v", state)
	}

	// Only who may manage the event, only pieces of its program, only the club.
	if err := conducts.Lead(clubID, "flutist", eventID, program[0].ID); !errors.Is(err, service.ErrManageForbidden) {
		t.Errorf("member leads: %v", err)
	}
	if err := conducts.Lead(clubID, "12345", eventID, "unknown"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown piece: %v", err)
	}
	if _, err := conducts.Get(clubID, "stranger", eventID); !errors.Is(err, service.ErrNoClubAccess) {
		t.Errorf("stranger: %v", err)
	}

	// Somebody else takes over; the first one cannot end that.
	lead("deputy", program[0].ID)
	expectEvent(t, flutist, "club_event_conducted")
	if err := conducts.Stop(clubID, "12345", eventID); err != nil {
		t.Fatal(err)
	}
	expectNoEvent(t, flutist)
	if err := conducts.Stop(clubID, "deputy", eventID); err != nil {
		t.Fatal(err)
	}
	expectEvent(t, flutist, "club_event_conducted")
	if state, _ = conducts.Get(clubID, "flutist", eventID); state.Active {
		t.Errorf("after the end: %+v", state)
	}

	// Without a sign of life it ends by itself.
	lead("12345", program[0].ID)
	now = now.Add(service.ConductKeep + time.Second)
	if state, _ = conducts.Get(clubID, "flutist", eventID); state.Active {
		t.Errorf("abandoned: %+v", state)
	}
}

func TestSectionLeaderConductsOnlyTheirRehearsal(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	flutes := createSection(t, app, clubID, "Flöten")
	seedClubMember(t, clubID, "leader", "MITGLIED")
	seedClubMember(t, clubID, "trumpeter", "MITGLIED")
	assignSection(t, app, clubID, "leader", &flutes, true, fiber.StatusNoContent)
	whole := createEvent(t, app, clubID, "Concert")
	own := createEvent(t, app, clubID, "Flutes")
	if _, err := testDB.Exec("UPDATE club_events SET section_fk = ? WHERE id = ?", flutes, own); err != nil {
		t.Fatal(err)
	}

	_, events, _ := newHubBackedServices(t)
	conducts := service.NewConductService(testQueries, &events)
	for eventID, want := range map[string]bool{whole: false, own: true} {
		if state, err := conducts.Get(clubID, "leader", eventID); err != nil || state.MayConduct != want {
			t.Errorf("may conduct: %+v %v, want %v", state, err, want)
		}
	}
	if _, err := conducts.Get(clubID, "trumpeter", own); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("another section: %v", err)
	}
}

func TestConductEndpoints(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Concert")
	putProgram(t, app, clubID, eventID, `{"entries":[{"title":"Overture"}]}`)
	entryID := getProgram(t, app, clubID, eventID)[0].ID
	url := "http://localhost/api/v1/clubs/" + clubID + "/events/" + eventID + "/conduct"

	type state struct {
		Active, Mine bool
		EntryID      string
	}
	put := func(entryID string) int {
		return sendJSON(t, app, "PUT", url, map[string]string{"entryId": entryID}).StatusCode
	}
	if status := put(entryID); status != http.StatusNoContent {
		t.Fatalf("lead: %d", status)
	}
	if got := decodeJSON[state](t, doRequest(t, app, "GET", url), http.StatusOK); got != (state{true, true, entryID}) {
		t.Errorf("state: %+v", got)
	}
	if status := put("other"); status != http.StatusNotFound {
		t.Errorf("unknown piece: %d", status)
	}
	if res := doRequest(t, app, "DELETE", url); res.StatusCode != http.StatusNoContent {
		t.Errorf("stop: %d", res.StatusCode)
	}
	if got := decodeJSON[state](t, doRequest(t, app, "GET", url), http.StatusOK); got.Active {
		t.Errorf("after: %+v", got)
	}
}
