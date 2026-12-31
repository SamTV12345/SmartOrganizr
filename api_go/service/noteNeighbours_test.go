package service

import (
	"api_go/models"
	"testing"
)

// Opening a piece next to a subfolder used to crash the server.
func TestFindPreviousAndNextNoteSkipsFolders(t *testing.T) {
	note := func(id string) models.Note { return models.Note{Id: id} }
	elements := []models.Element{models.Folder{}, note("a"), models.Folder{}, note("b"), note("c"), models.Folder{}}
	name := func(n *models.Note) string {
		if n == nil {
			return "-"
		}
		return n.Id
	}
	for _, c := range []struct {
		id, previous, next string
		index              int
	}{{"a", "-", "b", 1}, {"b", "a", "c", 3}, {"c", "b", "-", 4}} {
		previous, next, index, err := findPreviousAndNextNote(c.id, elements)
		if err != nil || name(previous) != c.previous || name(next) != c.next || index != c.index {
			t.Errorf("%s: %s %s %d %v", c.id, name(previous), name(next), index, err)
		}
	}
	if _, _, _, err := findPreviousAndNextNote("missing", elements); err == nil {
		t.Error("expected an error")
	}
}
