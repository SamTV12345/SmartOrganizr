package tests

import (
	"api_go/controllers/dto"
	"net/http"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func gemaURL(clubID, eventID string) string {
	return "http://localhost/api/v1/clubs/" + clubID + "/events/" + eventID + "/program/gema"
}

func getGemaWorks(t *testing.T, app *fiber.App, clubID, eventID string) dto.GemaWorkListDto {
	t.Helper()
	return decodeJSON[dto.GemaWorkListDto](t, doRequest(t, app, "GET", gemaURL(clubID, eventID)), http.StatusOK)
}

func TestGemaWorkListSourcesAndGaps(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	composer := createAuthorForTest(t, app)
	arranger := createAuthorForTest(t, app)
	note := decodeJSON[dto.Note](t, postJSON(t, app, "http://localhost/api/v1/elements/notes", dto.NotePostDto{
		AuthorId: composer.ID, ArrangerId: arranger.ID, NumberOfPages: 1,
		ParentId: createFolderForNoteTest(t, app), Name: "Aus der Bibliothek",
	}), http.StatusOK)
	archive := createScore(t, app, clubID, "Abel Tasman") // composer Kees Vlak, no arranger

	event := decodeJSON[dto.ClubEventDto](t, postJSON(t, app, "http://localhost/api/v1/clubs/"+clubID+"/events", map[string]any{
		"summary": "Herbstkonzert", "eventType": "CONCERT", "location": "Stadthalle", "startDate": "2030-10-05T18:00:00Z",
	}), http.StatusOK)

	if res := putProgram(t, app, clubID, event.ID, `{"entries":[`+
		`{"title":"Note","noteId":"`+note.Id+`","durationMinutes":5},`+
		`{"title":"Archiv","scoreId":"`+archive.ID+`","durationMinutes":7},`+
		`{"title":"Beides","noteId":"`+note.Id+`","scoreId":"`+archive.ID+`","durationMinutes":7},`+
		`{"title":"Frei"}]}`); res.StatusCode != http.StatusOK {
		t.Fatalf("put program: %d", res.StatusCode)
	}

	list := getGemaWorks(t, app, clubID, event.ID)
	if list.ClubName == "" || list.EventName != "Herbstkonzert" || list.Location != "Stadthalle" || list.Date == "" {
		t.Fatalf("unexpected header: %+v", list)
	}
	if len(list.Works) != 4 {
		t.Fatalf("expected 4 works, got %+v", list.Works)
	}
	w := list.Works
	if w[0].Position != 1 || w[0].Title != "Note" || w[0].Source != "note" ||
		w[0].Composer == nil || *w[0].Composer != composer.Name ||
		w[0].Arranger == nil || *w[0].Arranger != arranger.Name ||
		w[0].DurationMinutes == nil || *w[0].DurationMinutes != 5 || len(w[0].Missing) != 0 {
		t.Fatalf("unexpected note work: %+v", w[0])
	}
	for _, i := range []int{1, 2} { // the archive also wins when a note is linked
		if w[i].Source != "score" || w[i].Composer == nil || *w[i].Composer != "Kees Vlak" ||
			w[i].Arranger != nil || !slices.Equal(w[i].Missing, []string{"arranger"}) {
			t.Fatalf("unexpected archive work %d: %+v", i, w[i])
		}
	}
	if w[3].Source != "none" || w[3].Composer != nil || !slices.Equal(w[3].Missing, []string{"composer", "arranger", "duration"}) {
		t.Fatalf("free text must be marked, not guessed: %+v", w[3])
	}
}

func TestGemaWorkListEmptyProgram(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	list := getGemaWorks(t, app, clubID, createEvent(t, app, clubID, "Leer"))
	if list.Works == nil || len(list.Works) != 0 {
		t.Fatalf("expected empty works array, got %+v", list.Works)
	}
}

func TestGemaWorkListAccess(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	eventID := createEvent(t, app, clubID, "Konzert")
	otherClubID := createClubForTest(t, app)

	// Leader of both clubs, but the event belongs to the first one.
	if res := doRequest(t, app, "GET", gemaURL(otherClubID, eventID)); res.StatusCode != http.StatusNotFound {
		t.Fatalf("event of another club: expected 404, got %d", res.StatusCode)
	}

	demoteTestUserToMember(t, app, clubID, "gema-boss")
	if res := doRequest(t, app, "GET", gemaURL(clubID, eventID)); res.StatusCode != http.StatusForbidden {
		t.Fatalf("plain member: expected 403, got %d", res.StatusCode)
	}

	if _, err := foreignTestDB(t).Exec("DELETE FROM club_participant WHERE club_id = ? AND user_id = '12345'", clubID); err != nil {
		t.Fatalf("remove membership: %v", err)
	}
	if res := doRequest(t, app, "GET", gemaURL(clubID, eventID)); res.StatusCode != http.StatusForbidden {
		t.Fatalf("non-member: expected 403, got %d", res.StatusCode)
	}
}

// A note whose owner is not in the club must not leak its composer.
func TestGemaWorkListIgnoresNotesFromOutsideTheClub(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	eventID := createEvent(t, app, clubID, "Konzert")
	putProgram(t, app, clubID, eventID, `{"entries":[{"title":"Fremd","noteId":"`+noteID+`"}]}`)

	rawDB := foreignTestDB(t)
	owner := seedForeignUser(t, rawDB)
	if _, err := rawDB.Exec("UPDATE elements SET user_id_fk = ? WHERE id = ?", owner, noteID); err != nil {
		t.Fatalf("reassign note: %v", err)
	}
	if w := getGemaWorks(t, app, clubID, eventID).Works; len(w) != 1 || w[0].Composer != nil || w[0].Source != "none" {
		t.Fatalf("foreign note must not be used: %+v", w)
	}
}
