package tests

import (
	"api_go/controllers/dto"
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

type pagesNote struct {
	NumberOfPages int
	PdfAvailable  bool
}

func photo(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := range picture.Pix {
		picture.Pix[i] = byte(i * 31)
	}
	picture.Set(0, 0, color.White)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, picture, nil); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func sendPages(t *testing.T, app *fiber.App, noteID, query string, files ...[]byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for i, file := range files {
		part, err := form.CreateFormFile("files", strconv.Itoa(i))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(file)
	}
	_ = form.Close()
	req, _ := http.NewRequest("POST", "http://localhost/api/v1/elements/notes/"+noteID+"/pages"+query, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func orderPages(t *testing.T, app *fiber.App, noteID string, order ...int) *http.Response {
	t.Helper()
	return sendJSON(t, app, "PUT", "http://localhost/api/v1/elements/notes/"+noteID+"/pages", map[string][]int{"order": append([]int{}, order...)})
}

// storedPages opens the PDF of a piece and returns width and height of its pages.
func storedPages(t *testing.T, app *fiber.App, noteID string) [][2]int {
	t.Helper()
	res := doRequest(t, app, "GET", "http://localhost/api/v1/elements/"+noteID+"/pdf")
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(raw, []byte("%PDF")) {
		t.Fatalf("no PDF: %d %s %.20q", res.StatusCode, res.Header.Get("Content-Type"), raw)
	}
	dims, err := api.PageDims(context.Background(), bytes.NewReader(raw), nil)
	if err != nil {
		t.Fatal(err)
	}
	var out [][2]int
	for _, dim := range dims {
		out = append(out, [2]int{int(dim.Width), int(dim.Height)})
	}
	return out
}

var (
	upright   = [2]int{595, 842}
	landscape = [2]int{842, 595}
	letter    = [2]int{612, 792} // tinyPDF
)

func expectPages(t *testing.T, app *fiber.App, noteID string, want ...[2]int) {
	t.Helper()
	got := storedPages(t, app, noteID)
	if len(got) != len(want) {
		t.Fatalf("pages %v, want %v", got, want)
	}
	for i := range want {
		if got[i][0]-want[i][0] > 1 || want[i][0]-got[i][0] > 1 {
			t.Errorf("page %d is %v, want %v", i+1, got[i], want[i])
		}
	}
}

func TestAddAndReplacePages(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]

	// Photos and PDFs mixed, in the order they were sent.
	got := decodeJSON[pagesNote](t, sendPages(t, app, noteID, "", photo(t, 40, 60), tinyPDF()), http.StatusOK)
	if got != (pagesNote{2, true}) {
		t.Errorf("after two pages: %+v", got)
	}
	expectPages(t, app, noteID, upright, letter)

	// More pages later go behind.
	if got = decodeJSON[pagesNote](t, sendPages(t, app, noteID, "", photo(t, 60, 40)), http.StatusOK); got.NumberOfPages != 3 {
		t.Errorf("after the third: %+v", got)
	}
	expectPages(t, app, noteID, upright, letter, landscape)

	decodeJSON[pagesNote](t, sendPages(t, app, noteID, "?replace=true", tinyPDF()), http.StatusOK)
	expectPages(t, app, noteID, letter)
}

func TestUnreadablePagesChangeNothing(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	sendPages(t, app, noteID, "", tinyPDF())
	for name, c := range map[string]struct {
		file []byte
		want int
	}{
		"text":        {[]byte("no sheet music"), http.StatusUnsupportedMediaType},
		"damaged PDF": {[]byte("%PDF-1.4 oops"), http.StatusUnprocessableEntity},
	} {
		if res := sendPages(t, app, noteID, "", photo(t, 40, 60), c.file); res.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", name, res.StatusCode, c.want)
		}
	}
	if res := sendPages(t, app, noteID, ""); res.StatusCode != http.StatusBadRequest {
		t.Errorf("no files: %d", res.StatusCode)
	}
	if res := sendPages(t, app, "unknown", "", tinyPDF()); res.StatusCode != http.StatusNotFound {
		t.Errorf("unknown piece: %d", res.StatusCode)
	}
	expectPages(t, app, noteID, letter)
}

func TestOrderPagesMovesDrawings(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	sendPages(t, app, noteID, "", photo(t, 40, 60), tinyPDF(), photo(t, 60, 40))
	for page := 1; page <= 3; page++ {
		if _, err := testDB.Exec("INSERT INTO sheet_annotation (user_id, pdf_key, page, data) VALUES ('12345', ?, ?, ?)", noteID, page, `{"was":`+strconv.Itoa(page)+`}`); err != nil {
			t.Fatal(err)
		}
	}

	if got := decodeJSON[pagesNote](t, orderPages(t, app, noteID, 3, 1), http.StatusOK); got.NumberOfPages != 2 {
		t.Errorf("after ordering: %+v", got)
	}
	expectPages(t, app, noteID, landscape, upright)
	var drawn string
	if err := testDB.QueryRow("SELECT GROUP_CONCAT(page, ':', JSON_EXTRACT(data, '$.was') ORDER BY page) FROM sheet_annotation WHERE pdf_key = ?", noteID).Scan(&drawn); err != nil || drawn != "1:3,2:1" {
		t.Errorf("drawings: %q %v", drawn, err)
	}

	for _, order := range [][]int{{0}, {3}, {1, 1}} {
		if res := orderPages(t, app, noteID, order...); res.StatusCode != http.StatusBadRequest {
			t.Errorf("order %v: %d", order, res.StatusCode)
		}
	}
	if got := decodeJSON[pagesNote](t, orderPages(t, app, noteID), http.StatusOK); got.PdfAvailable {
		t.Errorf("without pages: %+v", got)
	}
}

// Photos used to be stored as they were when a piece was created.
func TestPhotosStoredAsPDFWorkAgain(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	old := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(photo(t, 60, 40))
	if _, err := testDB.Exec("UPDATE elements SET pdf_content = ? WHERE id = ?", old, noteID); err != nil {
		t.Fatal(err)
	}
	res := doRequest(t, app, "GET", "http://localhost/api/v1/elements/"+noteID+"/pdf")
	raw, _ := io.ReadAll(res.Body)
	if !bytes.HasPrefix(raw, []byte("%PDF")) {
		t.Fatalf("not a PDF: %.30q", raw)
	}
	decodeJSON[pagesNote](t, sendPages(t, app, noteID, "", tinyPDF()), http.StatusOK)
	if got := storedPages(t, app, noteID); len(got) != 2 {
		t.Errorf("pages: %v", got)
	}
}

// Wikidata does not know the composer of every work.
func TestPieceWithoutComposer(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	if _, err := testDB.Exec("UPDATE elements SET composer_id_fk = NULL WHERE id = ?", noteID); err != nil {
		t.Fatal(err)
	}
	url := "http://localhost/api/v1/elements/notes/" + noteID
	if res := doRequest(t, app, "GET", url); res.StatusCode != http.StatusOK {
		t.Errorf("open: %d", res.StatusCode)
	}
	if res := sendJSON(t, app, "PATCH", url, dto.NotePostDto{Name: "Traditional", NumberOfPages: 1}); res.StatusCode != http.StatusOK {
		t.Errorf("change: %d", res.StatusCode)
	}
	decodeJSON[pagesNote](t, sendPages(t, app, noteID, "", tinyPDF()), http.StatusOK)
}

// Two devices adding pages at the same moment must not overwrite each other.
func TestPagesAddedAtTheSameTime(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	const devices = 6
	var wg sync.WaitGroup
	for range devices {
		wg.Go(func() {
			if res := sendPages(t, app, noteID, "", tinyPDF()); res.StatusCode != http.StatusOK {
				t.Errorf("add: %d", res.StatusCode)
			}
		})
	}
	wg.Wait()
	if got := storedPages(t, app, noteID); len(got) != devices {
		t.Errorf("%d pages, want %d", len(got), devices)
	}
}

// Changing what is written about a piece must not touch its pages.
func TestEditingAPieceKeepsPagesAddedMeanwhile(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	sendPages(t, app, noteID, "", tinyPDF())
	res := sendJSON(t, app, "PATCH", "http://localhost/api/v1/elements/notes/"+noteID, dto.NotePostDto{Name: "New name", NumberOfPages: 1})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("edit: %d", res.StatusCode)
	}
	expectPages(t, app, noteID, letter)
}

// What goes wrong inside is for the log, not for the browser.
func TestInternalProblemsAreNotShown(t *testing.T) {
	app := SetupTest(t)
	noteID := createNotesForConcertTest(t, app, 1)[0]
	if _, err := testDB.Exec("RENAME TABLE note_score TO note_score_gone"); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = testDB.Exec("RENAME TABLE note_score_gone TO note_score") }()
	res := doRequest(t, app, "GET", scoreURL(noteID))
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusInternalServerError || strings.Contains(string(body), "note_score") {
		t.Errorf("%d %s", res.StatusCode, body)
	}
}
