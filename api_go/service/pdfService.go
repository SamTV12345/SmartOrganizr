package service

import (
	"api_go/models"
	"api_go/sheets/pdf"

	"github.com/gofiber/fiber/v3"
)

// GeneratePDFForFolder merges the stored PDFs of all notes directly inside the
// folder into a single PDF. The folder must belong to userId. Notes without a
// (valid) PDF are skipped.
func GeneratePDFForFolder(folderId string, userId string, folderservice FolderService) ([]byte, error) {
	folderToExport, err := folderservice.FindFolderByIdAndUser(folderId, userId)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "folder not found")
	}

	var pdfs [][]byte
	for _, element := range folderToExport.Elements {
		note, ok := element.(models.Note)
		if !ok || len(note.PDFContent) == 0 {
			continue
		}
		pages, err := pdf.Tool{}.FromStored(note.PDFContent)
		if err != nil {
			continue // one unreadable piece must not stop the whole export
		}
		pdfs = append(pdfs, pages)
	}
	if len(pdfs) == 0 {
		return nil, fiber.NewError(fiber.StatusNotFound, "folder contains no notes with a PDF")
	}

	return pdf.Merge(pdfs)
}
