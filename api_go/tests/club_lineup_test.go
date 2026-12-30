package tests

import (
	db2 "api_go/db"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

type lineupSection struct {
	SectionID  string `json:"sectionId"`
	MinLineup  *int   `json:"minLineup"`
	YesCount   int    `json:"yesCount"`
	MaybeCount int    `json:"maybeCount"`
	OpenCount  int    `json:"openCount"`
	NoCount    int    `json:"noCount"`
	Status     string `json:"status"`
	Members    []struct {
		UserID string `json:"userId"`
		Answer string `json:"answer"`
	} `json:"members"`
}

type eventLineup struct {
	EventID         string          `json:"eventId"`
	Sections        []lineupSection `json:"sections"`
	UnassignedCount int             `json:"unassignedCount"`
	NamesHidden     bool            `json:"namesHidden"`
}

func (l eventLineup) section(t *testing.T, id string) lineupSection {
	t.Helper()
	for _, s := range l.Sections {
		if s.SectionID == id {
			return s
		}
	}
	t.Fatalf("section %s not in lineup %+v", id, l)
	return lineupSection{}
}

func putMinLineup(t *testing.T, app *fiber.App, clubID, sectionID, value string, wantStatus int) {
	t.Helper()
	req, _ := http.NewRequest("PUT", "http://localhost/api/v1/clubs/"+clubID+"/sections/"+sectionID+"/min-lineup",
		bytes.NewBufferString(`{"minLineup":`+value+`}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("min lineup: %v", err)
	}
	if res.StatusCode != wantStatus {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("min lineup %s: expected %d, got %d: %s", value, wantStatus, res.StatusCode, raw)
	}
}

func getLineupJSON(t *testing.T, app *fiber.App, path string, wantStatus int, out any) {
	t.Helper()
	res := doRequest(t, app, "GET", "http://localhost/api/v1/clubs/"+path)
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != wantStatus {
		t.Fatalf("%s: expected %d, got %d: %s", path, wantStatus, res.StatusCode, raw)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("decode %s: %v (%s)", path, err, raw)
		}
	}
}

func seedLineupResponse(t *testing.T, eventID, userID, status string) {
	t.Helper()
	if err := testQueries.UpsertClubEventResponse(context.Background(), db2.UpsertClubEventResponseParams{
		EventID: eventID, UserID: userID, Status: status,
	}); err != nil {
		t.Fatalf("seed response: %v", err)
	}
}

func seedLineupAbsence(t *testing.T, clubID, userID string, day time.Time) {
	t.Helper()
	d := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	if err := testQueries.CreateClubAbsence(context.Background(), db2.CreateClubAbsenceParams{
		ID: "abs-" + userID, ClubID: clubID, UserID: userID, StartDate: d, EndDate: d,
	}); err != nil {
		t.Fatalf("seed absence: %v", err)
	}
}

func TestLineupCheck(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	horn := createSection(t, app, clubID, "Horn")
	tuba := createSection(t, app, clubID, "Tuba")
	for user, section := range map[string]string{"horn-1": horn, "horn-2": horn, "tuba-1": tuba} {
		seedClubMember(t, clubID, user, "MITGLIED")
		assignSection(t, app, clubID, user, &section, false, http.StatusNoContent)
	}
	putMinLineup(t, app, clubID, horn, "2", http.StatusNoContent)
	putMinLineup(t, app, clubID, tuba, "1", http.StatusNoContent)

	eventID := createEvent(t, app, clubID, "Konzert") // starts +48h
	registerID := createSectionEvent(t, app, clubID, "Hornprobe", horn)
	cancelledID := createEvent(t, app, clubID, "Abgesagt")
	if err := testQueries.SoftCancelClubEvent(context.Background(), db2.SoftCancelClubEventParams{ID: cancelledID, ClubID: clubID}); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	past := time.Now().Add(-48 * time.Hour).Format(time.RFC3339)
	if res := postJSON(t, app, "http://localhost/api/v1/clubs/"+clubID+"/events",
		map[string]any{"summary": "Vorbei", "eventType": "REHEARSAL", "startDate": past}); res.StatusCode != http.StatusOK {
		t.Fatalf("create past event: %d", res.StatusCode)
	}

	seedLineupResponse(t, eventID, "horn-1", "YES")
	// A one-day absence on the day of the event.
	seedLineupAbsence(t, clubID, "tuba-1", time.Now().Add(48*time.Hour).UTC())

	var list []eventLineup
	getLineupJSON(t, app, clubID+"/lineup", http.StatusOK, &list)
	byID := map[string]eventLineup{}
	for _, l := range list {
		byID[l.EventID] = l
	}
	if len(list) != 2 {
		t.Fatalf("expected only the two upcoming events, got %+v", list)
	}
	whole := byID[eventID]
	if h := whole.section(t, horn); h.YesCount != 1 || h.OpenCount != 1 || h.Status != "UNSURE" || len(h.Members) != 0 {
		t.Fatalf("horn: %+v", h)
	}
	if tb := whole.section(t, tuba); tb.NoCount != 1 || tb.Status != "MISSING" {
		t.Fatalf("tuba: %+v", tb)
	}
	if whole.UnassignedCount != 1 { // the LEITER plays in no section
		t.Fatalf("expected 1 unassigned, got %d", whole.UnassignedCount)
	}
	if r := byID[registerID]; len(r.Sections) != 1 || r.Sections[0].SectionID != horn || r.UnassignedCount != 0 {
		t.Fatalf("section event: %+v", r)
	}

	// An explicit confirmation beats the absence; the detail view has names.
	seedLineupResponse(t, eventID, "tuba-1", "YES")
	var detail eventLineup
	getLineupJSON(t, app, clubID+"/events/"+eventID+"/lineup", http.StatusOK, &detail)
	tb := detail.section(t, tuba)
	if tb.Status != "OK" || len(tb.Members) != 1 || tb.Members[0].Answer != "YES" || detail.NamesHidden {
		t.Fatalf("detail tuba: %+v", detail)
	}

	// Cancelled events have no check.
	getLineupJSON(t, app, clubID+"/events/"+cancelledID+"/lineup", http.StatusBadRequest, nil)

	// Clearing the minimum turns the check off.
	putMinLineup(t, app, clubID, tuba, "null", http.StatusNoContent)
	detail = eventLineup{} // omitted keys would keep old values
	getLineupJSON(t, app, clubID+"/events/"+eventID+"/lineup", http.StatusOK, &detail)
	if tb := detail.section(t, tuba); tb.Status != "" || tb.MinLineup != nil {
		t.Fatalf("cleared minimum: %+v", tb)
	}
}

func TestLineupNamesFollowFeedbackVisibility(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubWithVisibility(t, app, "only-authorized", "managers")
	tuba := createSection(t, app, clubID, "Tuba")
	seedClubMember(t, clubID, "tuba-1", "MITGLIED")
	user := "tuba-1"
	assignSection(t, app, clubID, user, &tuba, false, http.StatusNoContent)
	putMinLineup(t, app, clubID, tuba, "1", http.StatusNoContent)
	eventID := createEvent(t, app, clubID, "Konzert")

	var detail eventLineup
	getLineupJSON(t, app, clubID+"/events/"+eventID+"/lineup", http.StatusOK, &detail)
	if s := detail.section(t, tuba); s.OpenCount != 1 || len(s.Members) != 0 || !detail.NamesHidden {
		t.Fatalf("expected counts without names, got %+v", detail)
	}
}

func TestLineupPermissions(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	otherClubID := createClubForTest(t, app)
	tuba := createSection(t, app, clubID, "Tuba")
	foreignSection := createSection(t, app, otherClubID, "Tuba")
	eventID := createEvent(t, app, clubID, "Konzert")
	foreignEvent := createEvent(t, app, otherClubID, "Fremd")

	for _, invalid := range []string{"0", "-1", "1000"} {
		putMinLineup(t, app, clubID, tuba, invalid, http.StatusBadRequest)
	}
	// Sections and events of another club are not reachable through this one.
	putMinLineup(t, app, clubID, foreignSection, "1", http.StatusNotFound)
	getLineupJSON(t, app, clubID+"/events/"+foreignEvent+"/lineup", http.StatusNotFound, nil)

	// Plain members, even Registerführer, get neither the check nor the setting.
	demoteTestUserToMember(t, app, clubID, "lineup-boss")
	if err := testQueries.UpdateClubMemberSection(context.Background(), db2.UpdateClubMemberSectionParams{
		SectionFk: db2.NewSQLNullString(tuba), SectionLeader: true, ClubID: clubID, UserID: "12345",
	}); err != nil {
		t.Fatalf("seed section leader: %v", err)
	}
	getLineupJSON(t, app, clubID+"/lineup", http.StatusForbidden, nil)
	getLineupJSON(t, app, clubID+"/events/"+eventID+"/lineup", http.StatusForbidden, nil)
	putMinLineup(t, app, clubID, tuba, "1", http.StatusForbidden)

	// Non-members are rejected as well.
	if err := testQueries.DeleteClubMember(context.Background(), db2.DeleteClubMemberParams{ClubID: clubID, UserID: "12345"}); err != nil {
		t.Fatalf("remove member: %v", err)
	}
	getLineupJSON(t, app, clubID+"/lineup", http.StatusForbidden, nil)
	getLineupJSON(t, app, clubID+"/events/"+eventID+"/lineup", http.StatusForbidden, nil)
	putMinLineup(t, app, clubID, tuba, "1", http.StatusForbidden)
}
