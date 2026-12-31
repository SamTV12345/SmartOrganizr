package wiring

import (
	"context"
	"database/sql"

	"api_go/assistant/persistence"
	"api_go/assistant/services"
	"api_go/controllers"
	"api_go/kernel"
	library "api_go/library/services"
)

// newAssistant builds the assistant context.
func newAssistant(db *sql.DB, model services.Model, notes *library.Library, log services.Logger) controllers.Assistant {
	return controllers.Assistant{Chat: services.NewChat(persistence.NewSessions(db), model, assistantNotes{notes}, log)}
}

type assistantNotes struct{ library *library.Library }

func (a assistantNotes) Search(ctx context.Context, user kernel.UserID, name string) ([]services.Hit, int, error) {
	first := 0
	found, total, err := a.library.Notes(ctx, user, name, &first)
	hits := make([]services.Hit, 0, len(found))
	for _, note := range found {
		hit := services.Hit{ID: string(note.ID), Title: note.Name, Composer: note.ComposedBy.Name}
		if note.In != nil {
			hit.Folder = note.In.Name
		}
		hits = append(hits, hit)
	}
	return hits, total, err
}
