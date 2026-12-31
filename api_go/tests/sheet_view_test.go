package tests

import (
	"net/http"
	"testing"

	"api_go/controllers/dto"
)

func TestSheetViewIsKeptPerPlayer(t *testing.T) {
	app := SetupTest(t)
	const key = "part:club:score:part"
	get := func() *dto.ViewDto {
		return decodeJSON[dto.SheetViewDto](t, doRequest(t, app, "GET", v1+"sheet-view?key="+key), http.StatusOK).View
	}
	put := func(from, to string, octave int) int {
		return sendJSON(t, app, "PUT", v1+"sheet-view", dto.SheetViewPutDto{Key: key, From: from, To: to, Octave: octave, ReadNotes: true}).StatusCode
	}
	execSQL(t, "INSERT INTO user (id, side_bar_collapsed, username) VALUES ('other', 0, 'other')")
	execSQL(t, "INSERT INTO sheet_view (user_id, pdf_key, written_for, played_on, octaves, read_notes) VALUES ('other', ?, 'f', 'f', 0, 1)", key)
	if view := get(); view != nil {
		t.Fatalf("nothing chosen yet: %+v", view)
	}
	for _, want := range []dto.ViewDto{{From: "bb", To: "eb", Octave: -1, ReadNotes: true}, {From: "concert", To: "f", Octave: 2, ReadNotes: true}} {
		if status := put(want.From, want.To, want.Octave); status != http.StatusNoContent {
			t.Fatalf("put: %d", status)
		}
		if view := get(); view == nil || *view != want {
			t.Errorf("%+v, want %+v", view, want)
		}
	}
	if !rowExists(t, "SELECT 1 FROM sheet_view WHERE user_id = 'other' AND written_for = 'f'") {
		t.Error("the view of somebody else has changed")
	}
	if put("c", "f", 0) != http.StatusBadRequest || put("bb", "", 0) != http.StatusBadRequest || put("bb", "f", 3) != http.StatusBadRequest {
		t.Error("nonsense must be refused")
	}
}
