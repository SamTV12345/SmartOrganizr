package tests

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	clubs "api_go/clubs/domain"
	"api_go/kernel"
	news "api_go/messaging/domain"
	"api_go/schedule/domain"
	"api_go/schedule/services"

	"github.com/gofiber/fiber/v3"
)

// conductTest is a concert with two pieces, a deputy and a flutist who listens.
type conductTest struct {
	*services.Programs
	t       *testing.T
	club    kernel.ClubID
	event   kernel.EventID
	pieces  []programEntry
	flutist <-chan news.News
	now     time.Time
}

func newConductTest(t *testing.T) *conductTest {
	app := SetupTest(t)
	c := &conductTest{t: t, now: time.Now()}
	clubID := createClubForTest(t, app)
	seedClubMember(t, clubID, "flutist", "MITGLIED")
	seedClubMember(t, clubID, "deputy", "CO_LEITER")
	eventID := createEvent(t, app, clubID, "Concert")
	putProgram(t, app, clubID, eventID, `{"entries":[{"title":"Overture"},{"title":"March"}]}`)
	c.club, c.event, c.pieces = kernel.ClubID(clubID), kernel.EventID(eventID), getProgram(t, app, clubID, eventID)

	c.Programs = testApp.Schedule.Programs
	c.SetClock(func() time.Time { return c.now })
	c.flutist = listen(t, "flutist")
	return c
}

func (c *conductTest) lead(user kernel.UserID, piece int) {
	c.t.Helper()
	if err := c.Lead(context.Background(), c.club, user, c.event, c.pieces[piece].ID); err != nil {
		c.t.Fatalf("lead: %v", err)
	}
}

func (c *conductTest) stop(user kernel.UserID) {
	c.t.Helper()
	if err := c.Rest(context.Background(), c.club, user, c.event); err != nil {
		c.t.Fatalf("stop: %v", err)
	}
}

func (c *conductTest) seenBy(user kernel.UserID) services.ConductState {
	c.t.Helper()
	state, err := c.Conduct(context.Background(), c.club, user, c.event)
	if err != nil {
		c.t.Fatalf("get: %v", err)
	}
	return state
}

func TestConductTellsTheOthers(t *testing.T) {
	c := newConductTest(t)
	if state := c.seenBy("flutist"); state != (services.ConductState{}) {
		t.Fatalf("before: %+v", state)
	}

	// The start carries the name of the event, turning pages does not.
	c.lead("12345", 0)
	if ev := expectEvent(t, c.flutist, "club_event_conducted"); ev.Preview != "Concert" || ev.Event != c.event {
		t.Errorf("start: %+v", ev)
	}
	c.lead("12345", 1)
	if ev := expectEvent(t, c.flutist, "club_event_conducted"); ev.Preview != "" {
		t.Errorf("next piece: %+v", ev)
	}
	// A sign of life changes nothing for the others.
	c.lead("12345", 1)
	expectNoEvent(t, c.flutist)

	want := services.ConductState{Conduct: domain.Conduct{User: "12345", Name: c.seenBy("12345").Name, Entry: c.pieces[1].ID, Seen: c.now}, Active: true}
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
	if err := c.Lead(context.Background(), c.club, "flutist", c.event, c.pieces[0].ID); !errors.Is(err, domain.ErrMayNotManage) {
		t.Errorf("member leads: %v", err)
	}
	if err := c.Lead(context.Background(), c.club, "12345", c.event, "unknown"); !errors.Is(err, domain.ErrEntryNotFound) {
		t.Errorf("unknown piece: %v", err)
	}
	if _, err := c.Conduct(context.Background(), c.club, "stranger", c.event); !errors.Is(err, clubs.ErrNoAccess) {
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
	c.now = c.now.Add(domain.ConductKeep + time.Second)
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

	see := func(user kernel.UserID, event string) (services.ConductState, error) {
		return testApp.Schedule.Programs.Conduct(context.Background(), kernel.ClubID(clubID), user, kernel.EventID(event))
	}
	for eventID, want := range map[string]bool{whole: false, own: true} {
		if state, err := see("leader", eventID); err != nil || state.MayConduct != want {
			t.Errorf("may conduct: %+v %v, want %v", state, err, want)
		}
	}
	if _, err := see("trumpeter", own); !errors.Is(err, domain.ErrEventNotFound) {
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
