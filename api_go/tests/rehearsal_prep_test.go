package tests

import (
	db2 "api_go/db"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type rehearsalHint struct {
	ID          string  `json:"id"`
	ScoreID     *string `json:"scoreId"`
	Title       string  `json:"title"`
	SectionID   *string `json:"sectionId"`
	SectionName *string `json:"sectionName"`
	BarFrom     *int    `json:"barFrom"`
	BarTo       *int    `json:"barTo"`
	Text        string  `json:"text"`
	ForMe       bool    `json:"forMe"`
	Practiced   bool    `json:"practiced"`
	PlayStart   *int    `json:"playStart"`
	PartID      *string `json:"partId"`
}

func hintsURL(clubID, eventID string) string {
	return "http://localhost/api/v1/clubs/" + clubID + "/events/" + eventID + "/rehearsal-hints"
}

func listHints(t *testing.T, app *fiber.App, clubID, eventID string) []rehearsalHint {
	t.Helper()
	return decodeJSON[[]rehearsalHint](t, doRequest(t, app, "GET", hintsURL(clubID, eventID)), http.StatusOK)
}

func addHint(t *testing.T, app *fiber.App, clubID, eventID string, payload map[string]any) []rehearsalHint {
	t.Helper()
	return decodeJSON[[]rehearsalHint](t, postJSON(t, app, hintsURL(clubID, eventID), payload), http.StatusOK)
}

func wantStatus(t *testing.T, what string, res *http.Response, status int) {
	t.Helper()
	if res.StatusCode != status {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("%s: expected %d, got %d: %s", what, status, res.StatusCode, string(raw))
	}
}

func moveTestUserToSection(t *testing.T, clubID, sectionID string) {
	t.Helper()
	if err := testQueries.UpdateClubMemberSection(context.Background(), db2.UpdateClubMemberSectionParams{
		SectionFk: db2.NewSQLNullString(sectionID), ClubID: clubID, UserID: "12345",
	}); err != nil {
		t.Fatalf("move test user to section: %v", err)
	}
}

func TestRehearsalHintCrudOrderAndValidation(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Probe")
	flutes := createSection(t, app, clubID, "Flöten")
	s := createScore(t, app, clubID, "Abel Tasman")

	hints := addHint(t, app, clubID, eventID, map[string]any{
		"scoreId": s.ID, "sectionId": flutes, "barFrom": 40, "barTo": 64, "text": " Übergang langsam üben ",
	})
	h := hints[0]
	if h.Title != "Abel Tasman" || h.ScoreID == nil || h.SectionName == nil || *h.SectionName != "Flöten" ||
		h.BarFrom == nil || *h.BarFrom != 40 || h.BarTo == nil || *h.BarTo != 64 || h.Text != "Übergang langsam üben" {
		t.Fatalf("unexpected hint %+v", h)
	}
	if h.ForMe || h.PlayStart != nil || h.PartID != nil {
		t.Fatalf("leader without section and score without parts: %+v", h)
	}
	hints = addHint(t, app, clubID, eventID, map[string]any{"title": "Tonleitern"})
	if len(hints) != 2 || hints[1].Title != "Tonleitern" || !hints[1].ForMe {
		t.Fatalf("second hint goes last: %+v", hints)
	}
	first, second := hints[0].ID, hints[1].ID

	foreignClub := createClubForTest(t, app)
	foreignScore := createScore(t, app, foreignClub, "Fremd")
	foreignSection := createSection(t, app, foreignClub, "Fremd")
	invalid := map[string]map[string]any{
		"no title":        {"text": "x"},
		"reversed bars":   {"title": "X", "barFrom": 64, "barTo": 40},
		"only to":         {"title": "X", "barTo": 40},
		"bar zero":        {"title": "X", "barFrom": 0},
		"foreign score":   {"title": "X", "scoreId": foreignScore.ID},
		"foreign section": {"title": "X", "sectionId": foreignSection},
	}
	for name, payload := range invalid {
		wantStatus(t, "create "+name, postJSON(t, app, hintsURL(clubID, eventID), payload), http.StatusBadRequest)
		wantStatus(t, "update "+name, sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/"+first, payload), http.StatusBadRequest)
	}

	hints = decodeJSON[[]rehearsalHint](t, sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/"+second, map[string]any{"title": "Etüde", "barFrom": 8}), http.StatusOK)
	if hints[1].Title != "Etüde" || *hints[1].BarFrom != 8 || hints[1].BarTo != nil {
		t.Fatalf("unexpected update %+v", hints[1])
	}

	orderURL := hintsURL(clubID, eventID) + "/order"
	hints = decodeJSON[[]rehearsalHint](t, sendJSON(t, app, "PUT", orderURL, map[string]any{"ids": []string{second, first}}), http.StatusOK)
	if hints[0].ID != second || hints[1].ID != first {
		t.Fatalf("unexpected order %+v", hints)
	}
	for _, ids := range [][]string{{second}, {second, second}, {second, "nope"}} {
		wantStatus(t, "bad order", sendJSON(t, app, "PUT", orderURL, map[string]any{"ids": ids}), http.StatusBadRequest)
	}

	wantStatus(t, "delete", doRequest(t, app, "DELETE", hintsURL(clubID, eventID)+"/"+second), http.StatusNoContent)
	wantStatus(t, "delete again", doRequest(t, app, "DELETE", hintsURL(clubID, eventID)+"/"+second), http.StatusNotFound)

	// Deleting the score keeps the hint with its title.
	wantStatus(t, "delete score", doRequest(t, app, "DELETE", "http://localhost/api/v1/clubs/"+clubID+"/scores/"+s.ID), http.StatusNoContent)
	hints = listHints(t, app, clubID, eventID)
	if len(hints) != 1 || hints[0].Title != "Abel Tasman" || hints[0].ScoreID != nil {
		t.Fatalf("hint must survive its score: %+v", hints)
	}
}

func TestRehearsalHintForeignEventAndClub(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Probe")
	hint := addHint(t, app, clubID, eventID, map[string]any{"title": "A"})[0].ID
	otherClub := createClubForTest(t, app)
	otherEvent := createEvent(t, app, otherClub, "Andere Probe")

	// The event must belong to the club in the path, the hint to the event.
	wantStatus(t, "list", doRequest(t, app, "GET", hintsURL(otherClub, eventID)), http.StatusNotFound)
	wantStatus(t, "create", postJSON(t, app, hintsURL(otherClub, eventID), map[string]any{"title": "X"}), http.StatusNotFound)
	for _, base := range []string{hintsURL(otherClub, eventID), hintsURL(otherClub, otherEvent)} {
		wantStatus(t, "update", sendJSON(t, app, "PUT", base+"/"+hint, map[string]any{"title": "X"}), http.StatusNotFound)
		wantStatus(t, "delete", doRequest(t, app, "DELETE", base+"/"+hint), http.StatusNotFound)
		wantStatus(t, "practiced", sendJSON(t, app, "PUT", base+"/"+hint+"/practiced", map[string]any{"practiced": true}), http.StatusNotFound)
	}

	// A non-member gets nothing at all.
	seedClubMember(t, clubID, "hint-boss", "LEITER")
	if err := testQueries.DeleteClubMember(context.Background(), db2.DeleteClubMemberParams{ClubID: clubID, UserID: "12345"}); err != nil {
		t.Fatalf("leave club: %v", err)
	}
	wantStatus(t, "outsider list", doRequest(t, app, "GET", hintsURL(clubID, eventID)), http.StatusForbidden)
	wantStatus(t, "outsider create", postJSON(t, app, hintsURL(clubID, eventID), map[string]any{"title": "X"}), http.StatusForbidden)
	wantStatus(t, "outsider practiced", sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/"+hint+"/practiced", map[string]any{"practiced": true}), http.StatusForbidden)
}

func TestRehearsalHintMemberReadsAndTicksPrivately(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Probe")
	flutes := createSection(t, app, clubID, "Flöten")
	tubas := createSection(t, app, clubID, "Tuben")
	addHint(t, app, clubID, eventID, map[string]any{"title": "Alle"})
	addHint(t, app, clubID, eventID, map[string]any{"title": "Flöten", "sectionId": flutes})
	hints := addHint(t, app, clubID, eventID, map[string]any{"title": "Tuben", "sectionId": tubas})
	first := hintsURL(clubID, eventID) + "/" + hints[0].ID

	demoteTestUserToMember(t, app, clubID, "hint-boss")
	moveTestUserToSection(t, clubID, flutes)

	payload := map[string]any{"title": "Hijack"}
	wantStatus(t, "member create", postJSON(t, app, hintsURL(clubID, eventID), payload), http.StatusForbidden)
	wantStatus(t, "member update", sendJSON(t, app, "PUT", first, payload), http.StatusForbidden)
	wantStatus(t, "member delete", doRequest(t, app, "DELETE", first), http.StatusForbidden)
	wantStatus(t, "member order", sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/order", map[string]any{"ids": []string{}}), http.StatusForbidden)

	hints = listHints(t, app, clubID, eventID)
	if len(hints) != 3 || !hints[0].ForMe || !hints[1].ForMe || hints[2].ForMe {
		t.Fatalf("flutist: general and own hints are forMe, others visible: %+v", hints)
	}

	// Another member's tick never shows up for the caller.
	if err := testQueries.MarkRehearsalHintPracticed(context.Background(), db2.MarkRehearsalHintPracticedParams{HintID: hints[1].ID, UserID: "hint-boss"}); err != nil {
		t.Fatalf("seed foreign tick: %v", err)
	}
	for range 2 { // ticking twice is fine
		wantStatus(t, "tick", sendJSON(t, app, "PUT", first+"/practiced", map[string]any{"practiced": true}), http.StatusNoContent)
	}
	hints = listHints(t, app, clubID, eventID)
	if !hints[0].Practiced || hints[1].Practiced {
		t.Fatalf("only the own tick counts: %+v", hints)
	}
	wantStatus(t, "untick", sendJSON(t, app, "PUT", first+"/practiced", map[string]any{"practiced": false}), http.StatusNoContent)
	if listHints(t, app, clubID, eventID)[0].Practiced {
		t.Fatalf("tick must be cleared")
	}
}

func TestRehearsalHintRespectsSectionEvents(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	flutes := createSection(t, app, clubID, "Flöten")
	tubas := createSection(t, app, clubID, "Tuben")
	eventID := createSectionEvent(t, app, clubID, "Registerprobe", flutes)
	hint := addHint(t, app, clubID, eventID, map[string]any{"title": "Triller"})[0].ID // leader sees every event

	demoteTestUserToMember(t, app, clubID, "hint-boss")
	tick := func() *http.Response {
		return sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/"+hint+"/practiced", map[string]any{"practiced": true})
	}
	wantStatus(t, "no section list", doRequest(t, app, "GET", hintsURL(clubID, eventID)), http.StatusNotFound)
	moveTestUserToSection(t, clubID, tubas)
	wantStatus(t, "other section list", doRequest(t, app, "GET", hintsURL(clubID, eventID)), http.StatusNotFound)
	wantStatus(t, "other section tick", tick(), http.StatusNotFound)
	moveTestUserToSection(t, clubID, flutes)
	if hints := listHints(t, app, clubID, eventID); len(hints) != 1 {
		t.Fatalf("flutist should see the hint: %+v", hints)
	}
	wantStatus(t, "own section tick", tick(), http.StatusNoContent)
}

func TestRehearsalHintSurvivesProgramSaveAndResolvesSheetMusic(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Probe")
	flutes := createSection(t, app, clubID, "Flöten")
	s := createScore(t, app, clubID, "Abel Tasman")
	part := decodeJSON[score](t, uploadPart(t, app, clubID, s.ID, "Flöte", flutes, []byte(testPartPDF)), http.StatusOK).Parts[0].ID
	assignSection(t, app, clubID, "12345", &flutes, false, http.StatusNoContent)

	h := addHint(t, app, clubID, eventID, map[string]any{"scoreId": s.ID})[0]
	addHint(t, app, clubID, eventID, map[string]any{"title": "Ansage"})
	if h.PlayStart != nil || h.PartID == nil || *h.PartID != part {
		t.Fatalf("not in program: own archive part expected, got %+v", h)
	}
	wantStatus(t, "tick", sendJSON(t, app, "PUT", hintsURL(clubID, eventID)+"/"+h.ID+"/practiced", map[string]any{"practiced": true}), http.StatusNoContent)

	program := `{"entries":[{"title":"Ansage"},{"title":"Abel Tasman","scoreId":"` + s.ID + `"}]}`
	for range 2 {
		wantStatus(t, "put program", putProgram(t, app, clubID, eventID, program), http.StatusOK)
		hints := listHints(t, app, clubID, eventID)
		if len(hints) != 2 || hints[0].ID != h.ID || !hints[0].Practiced {
			t.Fatalf("hint and tick must survive saving the program: %+v", hints)
		}
		if hints[0].PlayStart == nil || *hints[0].PlayStart != 2 || hints[0].PartID != nil {
			t.Fatalf("in program: play mode at piece 2 expected, got %+v", hints[0])
		}
		if hints[1].PlayStart != nil || hints[1].PartID != nil {
			t.Fatalf("nothing to open for free text: %+v", hints[1])
		}
	}
	wantStatus(t, "clear program", putProgram(t, app, clubID, eventID, `{"entries":[]}`), http.StatusOK)
	if hints := listHints(t, app, clubID, eventID); len(hints) != 2 || hints[0].PlayStart != nil || hints[0].PartID == nil {
		t.Fatalf("after clearing the program: %+v", hints)
	}
}
