package tests

import (
	"api_go/controllers/dto"
	"api_go/sheets/domain"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

// reader stands in for the recognition, which has its own tests.
type reader func(pages [][]byte) (string, error)

func (r reader) Read(_ context.Context, photos domain.Photos) (domain.MusicXML, error) {
	out, err := r(photos)
	return domain.MusicXML(out), err
}

// useReader makes the next SetupTest use the given reader.
func useReader(t *testing.T, r reader) {
	t.Helper()
	outside.Notes = r
	t.Cleanup(func() { outside.Notes = nil })
}

func createPiece(t *testing.T, app *fiber.App) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"name": "Marsch", "authorId": createAuthorForTest(t, app).ID, "parentId": createFolderForNoteTest(t, app),
	})
	req, _ := http.NewRequest("POST", "http://localhost/api/v1/elements/notes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var note noteResponse
	if err := json.NewDecoder(res.Body).Decode(&note); err != nil || note.Id == "" {
		t.Fatalf("create piece: %d %v", res.StatusCode, err)
	}
	return note.Id
}

// scoreURL takes the id of a piece or the path to a club's part.
func scoreURL(id string) string {
	if strings.HasPrefix(id, "clubs/") {
		return "http://localhost/api/v1/" + id + "/notes"
	}
	return "http://localhost/api/v1/elements/notes/" + id + "/score"
}

func postScore(t *testing.T, app *fiber.App, noteID string, files ...string) int {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, content := range files {
		part, _ := form.CreateFormFile("files", "page")
		_, _ = io.WriteString(part, content)
	}
	form.Close()
	req, _ := http.NewRequest("POST", scoreURL(noteID), &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

func getScore(t *testing.T, app *fiber.App, noteID string) dto.NoteScoreDto {
	t.Helper()
	res := doRequest(t, app, "GET", scoreURL(noteID))
	var score dto.NoteScoreDto
	if err := json.NewDecoder(res.Body).Decode(&score); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("get score: %d %v", res.StatusCode, err)
	}
	return score
}

func waitForScore(t *testing.T, app *fiber.App, noteID string) dto.NoteScoreDto {
	t.Helper()
	for range 100 {
		if score := getScore(t, app, noteID); score.Status != "RUNNING" {
			return score
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("recognition did not finish")
	return dto.NoteScoreDto{}
}

const xmlScore = `<?xml version="1.0"?><score-partwise version="4.0"/>`

var (
	jpegPage = drawn(func(w io.Writer, picture image.Image) error { return jpeg.Encode(w, picture, nil) })
	pngPage  = drawn(png.Encode)
)

func drawn(encode func(io.Writer, image.Image) error) string {
	var out bytes.Buffer
	if err := encode(&out, image.NewGray(image.Rect(0, 0, 60, 80))); err != nil {
		panic(err)
	}
	return out.String()
}

func TestNoteScoreFromPhotos(t *testing.T) {
	received := make(chan [][]byte, 1)
	useReader(t, func(pages [][]byte) (string, error) { received <- pages; return xmlScore, nil })
	app := SetupTest(t)
	note := createPiece(t, app)

	if score := getScore(t, app, note); !score.Available || score.Status != "" {
		t.Fatalf("before: %+v", score)
	}
	if status := postScore(t, app, note, jpegPage, pngPage); status != http.StatusAccepted {
		t.Fatalf("start: %d", status)
	}
	if score := waitForScore(t, app, note); score.Status != "DONE" || score.MusicXML != xmlScore {
		t.Fatalf("after: %+v", score)
	}
	if pages := <-received; len(pages) != 2 || string(pages[0]) != jpegPage || string(pages[1]) != pngPage {
		t.Fatalf("pages must arrive complete and in order: %q", pages)
	}
	if res := doRequest(t, app, "DELETE", scoreURL(note)); res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", res.StatusCode)
	}
	if score := getScore(t, app, note); score.Status != "" || score.MusicXML != "" {
		t.Fatalf("deleted: %+v", score)
	}
}

func TestPhotosOfPieceAreKept(t *testing.T) {
	useReader(t, func([][]byte) (string, error) { return xmlScore, nil })
	app := SetupTest(t)
	id := createPiece(t, app)
	pages := func() pagesNote {
		return decodeJSON[struct{ CurrentNote pagesNote }](t, doRequest(t, app, "GET", v1+"elements/notes/"+id), http.StatusOK).CurrentNote
	}
	// Every device sees the photos themselves, not only what was read in them.
	postScore(t, app, id, jpegPage, pngPage)
	waitForScore(t, app, id)
	if got := pages(); !got.PdfAvailable || got.NumberOfPages != 2 {
		t.Errorf("first photos: %+v", got)
	}
	// Photos of a piece with pages are only read, e.g. its own PDF drawn by the browser.
	postScore(t, app, id, jpegPage)
	waitForScore(t, app, id)
	if got := pages(); got.NumberOfPages != 2 {
		t.Errorf("read again: %+v", got)
	}
}

// A failed second attempt must not cost the user the first, good result.
func TestNoteScoreFailureKeepsLastResult(t *testing.T) {
	answers := []struct {
		err    error
		expect string
	}{{nil, ""}, {domain.ErrNoStaves, "NO_STAVES"}, {context.DeadlineExceeded, "TIMEOUT"}, {errors.New("broken image"), "FAILED"}}
	next := 0
	useReader(t, func([][]byte) (string, error) { return xmlScore, answers[next].err })
	app := SetupTest(t)
	note := createPiece(t, app)
	for next = range answers {
		postScore(t, app, note, jpegPage)
		if score := waitForScore(t, app, note); score.Error != answers[next].expect || score.MusicXML != xmlScore {
			t.Fatalf("answer %d: %+v", next, score)
		}
	}
}

func TestNoteScoreRunsOncePerNote(t *testing.T) {
	release := make(chan struct{})
	useReader(t, func([][]byte) (string, error) { <-release; return xmlScore, nil })
	app := SetupTest(t)
	note := createPiece(t, app)

	postScore(t, app, note, jpegPage)
	if status := postScore(t, app, note, jpegPage); status != http.StatusConflict {
		t.Errorf("second start: %d", status)
	}
	if res := doRequest(t, app, "DELETE", scoreURL(note)); res.StatusCode != http.StatusConflict {
		t.Errorf("delete while running: %d", res.StatusCode)
	}
	close(release)
	if score := waitForScore(t, app, note); score.Status != "DONE" {
		t.Errorf("after: %+v", score)
	}
}

func TestNoteScoreRejects(t *testing.T) {
	useReader(t, func([][]byte) (string, error) { t.Error("must not be called"); return "", nil })
	app := SetupTest(t)
	note := createPiece(t, app)

	if status := postScore(t, app, note); status != http.StatusBadRequest {
		t.Errorf("no photo: %d", status)
	}
	if status := postScore(t, app, note, "just text"); status != http.StatusBadRequest {
		t.Errorf("wrong file type: %d", status)
	}
	if _, err := testDB.Exec("INSERT INTO user (id, side_bar_collapsed) VALUES ('someone-else', false)"); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec("UPDATE elements SET user_id_fk = 'someone-else' WHERE id = ?", note); err != nil {
		t.Fatal(err)
	}
	if status := postScore(t, app, note, jpegPage); status != http.StatusNotFound {
		t.Errorf("someone else's piece: %d", status)
	}
	for _, method := range []string{"GET", "DELETE"} {
		if res := doRequest(t, app, method, scoreURL(note)); res.StatusCode != http.StatusNotFound {
			t.Errorf("%s someone else's piece: %d", method, res.StatusCode)
		}
	}
}

func TestNoteScoreInterruptedByRestart(t *testing.T) {
	app := SetupTest(t)
	note := createPiece(t, app)
	if score := getScore(t, app, note); score.Available {
		t.Errorf("no networks: %+v", score)
	}
	if status := postScore(t, app, note, jpegPage); status != http.StatusServiceUnavailable {
		t.Errorf("no networks: %d", status)
	}
	if _, err := testDB.Exec("INSERT INTO note_score (id, note_id, status) VALUES (?, ?, 'RUNNING')", note, note); err != nil {
		t.Fatal(err)
	}
	if score := getScore(t, SetupTest(t), note); score.Status != "FAILED" {
		t.Errorf("after restart: %+v", score)
	}
	// Goes with its piece.
	if res := doRequest(t, app, "DELETE", "http://localhost/api/v1/elements/"+note); res.StatusCode != http.StatusNoContent {
		t.Errorf("delete piece: %d", res.StatusCode)
	}
	if _, err := storedNotes(t, note); err == nil {
		t.Error("score still there")
	}
}

func storedNotes(t *testing.T, id string) (status string, err error) {
	t.Helper()
	err = testDB.QueryRow("SELECT status FROM note_score WHERE id = ?", id).Scan(&status)
	return status, err
}

func putScore(t *testing.T, app *fiber.App, noteID, musicXML string) int {
	t.Helper()
	body, _ := json.Marshal(dto.NoteScorePutDto{MusicXML: musicXML})
	req, _ := http.NewRequest("PUT", scoreURL(noteID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

func TestNoteScoreCorrection(t *testing.T) {
	const corrected = `<?xml version="1.0"?><score-partwise version="4.0"><part id="P1"/></score-partwise>`
	release := make(chan struct{}, 1)
	useReader(t, func([][]byte) (string, error) { <-release; return xmlScore, nil })
	app := SetupTest(t)
	note := createPiece(t, app)

	if status := putScore(t, app, note, corrected); status != http.StatusNotFound {
		t.Errorf("nothing read yet: %d", status)
	}
	release <- struct{}{}
	postScore(t, app, note, jpegPage)
	waitForScore(t, app, note)
	for range 2 { // the same content again is fine as well
		if status := putScore(t, app, note, corrected); status != http.StatusNoContent {
			t.Fatalf("correct: %d", status)
		}
	}
	for _, invalid := range []string{"", "no xml", "<html></html>", "<score-partwise>"} {
		if status := putScore(t, app, note, invalid); status != http.StatusBadRequest {
			t.Errorf("%q: %d", invalid, status)
		}
	}
	if score := getScore(t, app, note); score.MusicXML != corrected || score.Status != "DONE" {
		t.Errorf("after: %+v", score)
	}

	postScore(t, app, note, jpegPage)
	if status := putScore(t, app, note, corrected); status != http.StatusConflict {
		t.Errorf("while reading: %d", status)
	}
	release <- struct{}{}
	waitForScore(t, app, note)

	if _, err := testDB.Exec("INSERT INTO user (id, side_bar_collapsed) VALUES ('someone-else', false)"); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec("UPDATE elements SET user_id_fk = 'someone-else' WHERE id = ?", note); err != nil {
		t.Fatal(err)
	}
	if status := putScore(t, app, note, corrected); status != http.StatusNotFound {
		t.Errorf("someone else's piece: %d", status)
	}
}

func TestPartScore(t *testing.T) {
	const corrected = `<score-partwise version="4.0"><part id="P1"/></score-partwise>`
	useReader(t, func([][]byte) (string, error) { return xmlScore, nil })
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	piece := createScore(t, app, clubID, "Alte Kameraden")
	uploaded := decodeJSON[score](t, uploadPart(t, app, clubID, piece.ID, "1. Horn in F", "", []byte(testPartPDF)), http.StatusOK)
	other := createScore(t, app, clubID, "Florentiner Marsch")
	path := "clubs/" + clubID + "/scores/" + piece.ID + "/parts/" + uploaded.Parts[0].ID

	type archive struct {
		CanReadNotes bool
		Parts        []struct {
			HasNotes    bool
			NotesStatus string
		}
	}
	inArchive := func() archive {
		return decodeJSON[archive](t, doRequest(t, app, "GET", "http://localhost/api/v1/clubs/"+clubID+"/scores/"+piece.ID), http.StatusOK)
	}
	if a := inArchive(); !a.CanReadNotes || a.Parts[0].HasNotes || a.Parts[0].NotesStatus != "" {
		t.Errorf("before: %+v", a)
	}
	if status := postScore(t, app, path, jpegPage); status != http.StatusAccepted {
		t.Fatalf("start: %d", status)
	}
	if got := waitForScore(t, app, path); got.MusicXML != xmlScore {
		t.Fatalf("after: %+v", got)
	}
	if a := inArchive(); !a.Parts[0].HasNotes || a.Parts[0].NotesStatus != "DONE" {
		t.Errorf("after: %+v", a)
	}
	if status := putScore(t, app, path, corrected); status != http.StatusNoContent {
		t.Errorf("correct: %d", status)
	}
	wrong := "clubs/" + clubID + "/scores/" + other.ID + "/parts/" + uploaded.Parts[0].ID
	if res := doRequest(t, app, "GET", scoreURL(wrong)); res.StatusCode != http.StatusNotFound {
		t.Errorf("part of another piece: %d", res.StatusCode)
	}

	// Plain members see the notes, but do not change them for everybody.
	if _, err := testDB.Exec("UPDATE club_participant SET role = 'MITGLIED' WHERE club_id = ?", clubID); err != nil {
		t.Fatal(err)
	}
	if got := getScore(t, app, path); got.MusicXML != corrected {
		t.Errorf("member: %+v", got)
	}
	if status := postScore(t, app, path, jpegPage); status != http.StatusForbidden {
		t.Errorf("member reads: %d", status)
	}
	if status := putScore(t, app, path, corrected); status != http.StatusForbidden {
		t.Errorf("member corrects: %d", status)
	}
	if res := doRequest(t, app, "DELETE", scoreURL(path)); res.StatusCode != http.StatusForbidden {
		t.Errorf("member deletes: %d", res.StatusCode)
	}
	if _, err := testDB.Exec("DELETE FROM club_participant WHERE club_id = ?", clubID); err != nil {
		t.Fatal(err)
	}
	if res := doRequest(t, app, "GET", scoreURL(path)); res.StatusCode != http.StatusForbidden {
		t.Errorf("stranger: %d", res.StatusCode)
	}

	// The notes go with their part.
	if _, err := testDB.Exec("DELETE FROM club_score_part"); err != nil {
		t.Fatal(err)
	}
	if _, err := storedNotes(t, uploaded.Parts[0].ID); err == nil {
		t.Error("notes still there")
	}
}
