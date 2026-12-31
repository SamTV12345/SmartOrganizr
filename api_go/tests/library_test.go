package tests

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"api_go/controllers/dto"

	"github.com/gofiber/fiber/v3"
)

const v1 = "http://localhost/api/v1/"

func newFolder(t *testing.T, app *fiber.App, name, parent string) dto.Folder {
	t.Helper()
	in := map[string]any{"name": name}
	if parent != "" {
		in["parentId"] = parent
	}
	return decodeJSON[dto.Folder](t, postJSON(t, app, v1+"elements/folders", in), http.StatusOK)
}

func newPiece(t *testing.T, app *fiber.App, in map[string]any) dto.Note {
	t.Helper()
	return decodeJSON[dto.Note](t, postJSON(t, app, v1+"elements/notes", in), http.StatusOK)
}

func TestOfflineDataHasFolders(t *testing.T) {
	app := SetupTest(t)
	newFolder(t, app, "Below", newFolder(t, app, "Top", "").Id)
	offline := decodeJSON[struct{ Folders []dto.Folder }](t, doRequest(t, app, "GET", v1+"users/offline"), http.StatusOK)
	if len(offline.Folders) != 2 {
		t.Errorf("%+v", offline.Folders)
	}
}

func TestSearchOfAuthorsCounts(t *testing.T) {
	app := SetupTest(t)
	for _, name := range []string{"Alfred Reed", "Kees Vlak"} {
		wantStatus(t, name, postJSON(t, app, v1+"authors", map[string]string{"name": name}), http.StatusOK)
	}
	found := decodeJSON[dto.PagedAuthorRepresentationModelList](t, doRequest(t, app, "GET", v1+"authors?page=0&name=reed"), http.StatusOK)
	if len(found.Embedded.AuthorRepresentationModelList) != 1 || found.Page.TotalElements != 1 {
		t.Errorf("%+v", found)
	}
}

func TestNotesOfAuthorIncludeArrangements(t *testing.T) {
	app := SetupTest(t)
	author, folder := createAuthorForTest(t, app), newFolder(t, app, "Folder", "")
	newPiece(t, app, map[string]any{"name": "Composed", "parentId": folder.Id, "authorId": author.ID, "pdfContent": string(tinyPDF())})
	newPiece(t, app, map[string]any{"name": "Arranged", "parentId": folder.Id, "arrangerId": author.ID})
	newPiece(t, app, map[string]any{"name": "Neither", "parentId": folder.Id})

	res := doRequest(t, app, "GET", v1+"authors/"+author.ID+"/notes")
	raw, _ := io.ReadAll(res.Body)
	if text := string(raw); !strings.Contains(text, "Composed") || !strings.Contains(text, "Arranged") || strings.Contains(text, "Neither") || strings.Contains(text, "%PDF") {
		t.Errorf("%s", raw)
	}
}

func TestFolderCannotContainItself(t *testing.T) {
	app := SetupTest(t)
	top := newFolder(t, app, "Top", "")
	middle := newFolder(t, app, "Middle", top.Id)
	bottom := newFolder(t, app, "Bottom", middle.Id)
	for _, target := range []string{top.Id, bottom.Id} {
		wantStatus(t, "move", doRequest(t, app, "PATCH", v1+"elements/"+top.Id+"/"+target), http.StatusConflict)
		wantStatus(t, "edit", sendJSON(t, app, "PATCH", v1+"elements/folders/"+top.Id, map[string]string{"name": "Top", "parentId": target}), http.StatusConflict)
	}
	if !rowExists(t, "SELECT 1 FROM elements WHERE id = ? AND parent IS NULL", top.Id) {
		t.Error("the folder has moved")
	}
	wantStatus(t, "another folder", doRequest(t, app, "PATCH", v1+"elements/"+bottom.Id+"/"+top.Id), http.StatusNoContent)
}

func TestDeleteFolderWithPieceOfConcert(t *testing.T) {
	app := SetupTest(t)
	top := newFolder(t, app, "Top", "")
	below := newFolder(t, app, "Below", top.Id)
	kept := newPiece(t, app, map[string]any{"name": "Kept", "parentId": newFolder(t, app, "Other", "").Id})
	played := newPiece(t, app, map[string]any{"name": "Played", "parentId": below.Id})
	concert := createConcertViaAPI(t, app, []string{played.Id, kept.Id})

	if res := doRequest(t, app, "DELETE", v1+"elements/"+top.Id); res.StatusCode >= 300 {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("delete: %d %s", res.StatusCode, raw)
	}
	if rowExists(t, "SELECT 1 FROM elements WHERE id IN (?, ?, ?)", top.Id, below.Id, played.Id) {
		t.Error("something is left")
	}
	assertProgramOrder(t, decodeJSON[dto.ConcertDto](t, doRequest(t, app, "GET", v1+"concerts/"+concert.Id), http.StatusOK), []string{kept.Id})
}

func TestPhoneNumberStaysAfterLogin(t *testing.T) {
	app := SetupTest(t)
	clubID := createClubForTest(t, app)
	execSQL(t, "UPDATE user SET telephoneNumber = '0681 4711' WHERE id = '12345'")
	wantStatus(t, "login", doRequest(t, app, "PUT", v1+"users/"), http.StatusOK)
	export, _ := io.ReadAll(doRequest(t, app, "GET", v1+"clubs/"+clubID+"/members/export").Body)
	if !strings.Contains(string(export), "0681 4711") {
		t.Errorf("the export has no phone number: %s", export)
	}
}
