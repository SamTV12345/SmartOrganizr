package service

import (
	"api_go/db"
	"api_go/models"
)

// PDF returns the pages of a piece as a PDF, whatever was stored. It is empty without pages.
func (n NoteService) PDF(userID, noteID string) ([]byte, error) {
	note, err := n.LoadNote(noteID, userID)
	if err != nil || len(note.PDFContent) == 0 {
		return nil, err
	}
	pdf, err := sheetPDF(note.PDFContent)
	if err != nil {
		// Better something the user can download than nothing.
		return decodeStoredPDF(note.PDFContent), nil
	}
	return pdf, nil
}

// AddPages puts photos and PDFs behind the pages of a piece, or in their place.
func (n NoteService) AddPages(userID, noteID string, files [][]byte, replace bool) (models.Note, error) {
	note, err := n.LoadNote(noteID, userID)
	if err != nil {
		return note, err
	}
	if !replace && len(note.PDFContent) > 0 {
		files = append([][]byte{note.PDFContent}, files...)
	}
	pdf, err := joinSheets(files)
	if err != nil {
		return note, err
	}
	return n.storePages(userID, note, pdf)
}

// OrderPages keeps the given pages in the given order; without any the PDF is removed.
// What was drawn on the pages moves with them.
func (n NoteService) OrderPages(userID, noteID string, order []int) (models.Note, error) {
	note, err := n.LoadNote(noteID, userID)
	if err != nil {
		return note, err
	}
	var pdf []byte
	if len(order) > 0 {
		if pdf, err = sheetPDF(note.PDFContent); err != nil {
			return note, err
		}
		if pdf, err = orderPages(pdf, order); err != nil {
			return note, err
		}
	}
	if note, err = n.storePages(userID, note, pdf); err != nil {
		return note, err
	}
	return note, n.moveAnnotations(userID, noteID, order)
}

func (n NoteService) storePages(userID string, note models.Note, pdf []byte) (models.Note, error) {
	if len(pdf) > 0 {
		count, err := pageCount(pdf)
		if err != nil {
			return note, ErrBrokenPDF
		}
		note.NumberOfPages = count
	}
	note.PDFContent, note.PdfAvailable = pdf, len(pdf) > 0
	return n.UpdateNote(userID, note)
}

func (n NoteService) moveAnnotations(userID, noteID string, order []int) error {
	drawn, err := n.Queries.ListSheetAnnotations(n.Ctx, db.ListSheetAnnotationsParams{UserID: userID, PdfKey: noteID})
	if err != nil || len(drawn) == 0 {
		return err
	}
	if err := n.Queries.DeleteSheetAnnotations(n.Ctx, db.DeleteSheetAnnotationsParams{UserID: userID, PdfKey: noteID}); err != nil {
		return err
	}
	for i, page := range order {
		for _, annotation := range drawn {
			if int(annotation.Page) != page {
				continue
			}
			err := n.Queries.UpsertSheetAnnotation(n.Ctx, db.UpsertSheetAnnotationParams{UserID: userID, PdfKey: noteID, Page: int32(i + 1), Data: annotation.Data})
			if err != nil {
				return err
			}
		}
	}
	return nil
}
