package wiring

import (
	"context"
	"database/sql"

	assistant "api_go/assistant/services"
	"api_go/controllers"
	users "api_go/identity/services"
	"api_go/library/persistence"
	"api_go/library/services"
	"api_go/library/wikidata"
	"api_go/sheets/pdf"
	sheets "api_go/sheets/services"
)

const (
	wikidataURL = "https://query.wikidata.org/sparql"
	userAgent   = "SmartOrganizr/1.0 (https://github.com/SamTV12345/SmartOrganizr)"
)

// newLibrary builds the library context.
func newLibrary(db *sql.DB, known *users.Users, pages *sheets.Pages, model assistant.Model, baseURL string) controllers.Library {
	elements, authors := persistence.NewElements(db), persistence.NewAuthors(db)
	library := services.NewLibrary(elements, authors, printer{})
	return controllers.Library{
		Library:   library,
		Authors:   services.NewAuthors(authors, library, wikidata.New(wikidataURL, userAgent)),
		Concerts:  services.NewConcerts(persistence.NewConcerts(db), library),
		Inventory: services.NewInventory(persistence.NewInventory(db), elements, eyes{model}),
		Pages:     pages,
		Users:     known,
		BaseURL:   baseURL,
	}
}

// printer joins PDFs with the tool of the sheets context.
type printer struct{}

func (printer) Join(stored [][]byte) ([]byte, error) {
	var readable [][]byte
	for _, one := range stored {
		// Pieces from old times may have a photo instead of a PDF, or something unreadable,
		// which must not stop the whole export.
		if pages, err := (pdf.Tool{}).FromStored(one); err == nil {
			readable = append(readable, pages)
		}
	}
	if len(readable) == 0 {
		return nil, nil
	}
	return pdf.Merge(readable)
}

// eyes lets the assistant look at photos for the inventory.
type eyes struct{ model assistant.Model }

func (e eyes) Title(ctx context.Context, imageBase64, mimeType string) (string, error) {
	if !e.model.Configured() {
		return "", nil
	}
	found, err := e.model.Identify(ctx, imageBase64, mimeType)
	if err != nil {
		return "", err
	}
	return found.Title + " " + found.Composer, nil
}
