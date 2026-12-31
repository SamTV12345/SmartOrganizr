package tests

import (
	"api_go/controllers/dto"
	"api_go/service"
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

// conductTest is a concert with two pieces, a deputy and a flutist who listens.
type conductTest struct {
	*service.ConductService
	t               *testing.T
	clubID, eventID string
	pieces          []programEntry
	flutist         <-chan service.NotificationEvent
	now             time.Time
}

func newConductTest(t *testing.T) *conductTest {
	app := SetupTest(t)
	c := &conductTest{t: t, now: time.Now()}
	c.clubID = createClubForTest(t, app)
	seedClubMember(t, c.clubID, "flutist", "MITGLIED")
	seedClubMember(t, c.clubID, "deputy", "CO_LEITER")
	c.eventID = createEvent(t, app, c.clubID, "Concert")
	putProgram(t, app, c.clubID, c.eventID, `{"entries":[{"title":"Overture"},{"title":"March"}]}`)
	c.pieces = getProgram(t, app, c.clubID, c.eventID)

	hub, events, _ := newHubBackedServices(t)
	c.ConductService = service.NewConductService(testQueries, &events)
	c.SetClock(func() time.Time { return c.now })
	flutist, unsubscribe := hub.Subscribe("flutist")
	t.Cleanup(unsubscribe)
	c.flutist = flutist
	return c
}

func (c *conductTest) lead(userID string, piece int) {
	c.t.Helper()
	if err := c.Lead(c.clubID, userID, c.eventID, c.pieces[piece].ID); err != nil {
		c.t.Fatalf("lead: %v", err)
	}
}

func (c *conductTest) stop(userID string) {
	c.t.Helper()
	if err := c.Stop(c.clubID, userID, c.eventID); err != nil {
		c.t.Fatalf("stop: %v", err)
	}
}

func (c *conductTest) seenBy(userID string) dto.ConductDto {
	c.t.Helper()
	state, err := c.Get(c.clubID, userID, c.eventID)
	if err != nil {
		c.t.Fatalf("get: %v", err)
	}
	return state
}

func TestConductTellsTheOthers(t *testing.T) {
	c := newConductTest(t)
	if state := c.seenBy("flutist"); state != (dto.ConductDto{}) {
		t.Fatalf("before: %+v", state)
	}

	// The start carries the name of the event, turning pages does not.
	c.lead("12345", 0)
	if ev := expectEvent(t, c.flutist, "club_event_conducted"); ev.Preview != "Concert" || ev.EventID != c.eventID {
		t.Errorf("start: %+v", ev)
	}
	c.lead("12345", 1)
	if ev := expectEvent(t, c.flutist, "club_event_conducted"); ev.Preview != "" {
		t.Errorf("next piece: %+v", ev)
	}
	// A sign of life changes nothing for the others.
	c.lead("12345", 1)
	expectNoEvent(t, c.flutist)

	want := dto.ConductDto{Active: true, Name: c.seenBy("12345").Name, EntryID: c.pieces[1].ID}
	if state := c.seenBy("flutist"); state != want || state.Name == "" {
		t.Errorf("member sees %+v", state)
	}
	want.Mine, want.MayConduct = true, true
	if state := c.seenBy("12345"); state != want {
		t.Errorf("conductor sees %+v", state)
	}
}

func TestConductRights(t *testing.T) {
	c := newConductTest(t)
	if err := c.Lead(c.clubID, "flutist", c.eventID, c.pieces[0].ID); !errors.Is(err, service.ErrManageForbidden) {
		t.Errorf("member leads: %v", err)
	}
	if err := c.Lead(c.clubID, "12345", c.eventID, "unknown"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unknown piece: %v", err)
	}
	if _, err := c.Get(c.clubID, "stranger", c.eventID); !errors.Is(err, service.ErrNoClubAccess) {
		t.Errorf("stranger: %v", err)
	}
}

func TestConductTakeOverAndEnd(t *testing.T) {
	c := newConductTest(t)
	c.lead("12345", 0)
	expectEvent(t, c.flutist, "club_event_conducted")

	// Somebody else takes over; the first one cannot end that.
	c.lead("deputy", 0)
	expectEvent(t, c.flutist, "club_event_conducted")
	c.stop("12345")
	expectNoEvent(t, c.flutist)
	c.stop("deputy")
	expectEvent(t, c.flutist, "club_event_conducted")
	if c.seenBy("flutist").Active {
		t.Error("still active after the end")
	}

	// Without a sign of life it ends by itself.
	c.lead("12345", 0)
	c.now = c.now.Add(service.ConductKeep + time.Second)
	if c.seenBy("flutist").Active {
		t.Error("still active without a sign of life")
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
