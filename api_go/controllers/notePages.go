package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/mappers"
	"api_go/models"
	"api_go/service"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

// PostNotePages godoc
// @Summary  Add pages to a piece: photos and PDFs, in order
// @Tags     elements
// @Accept   mpfd
// @Produce  json
// @Param    noteId   path      string  true   "Note ID"
// @Param    files    formData  file    true   "PDF, JPEG or PNG"
// @Param    replace  query     bool    false  "Replace the present pages"
// @Success  200  {object}  dto.Note
// @Router   /v1/elements/notes/{noteId}/pages [post]
func PostNotePages(c fiber.Ctx) error {
	files, err := uploadedFiles(c)
	if err != nil || len(files) == 0 {
		return fiber.NewError(fiber.StatusBadRequest, "no files")
	}
	note, err := GetLocal[service.NoteService](c, constants.NoteService).AddPages(GetLocal[string](c, "userId"), c.Params("noteId"), files, c.Query("replace") == "true")
	return sendNotePages(c, note, err)
}

// PutNotePages godoc
// @Summary  Put the pages of a piece in another order; pages left out are removed
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    noteId  path  string            true  "Note ID"
// @Param    body    body  dto.PageOrderDto  true  "Pages, counted from 1"
// @Success  200  {object}  dto.Note
// @Router   /v1/elements/notes/{noteId}/pages [put]
func PutNotePages(c fiber.Ctx) error {
	var body dto.PageOrderDto
	if err := c.Bind().Body(&body); err != nil || body.Order == nil {
		return fiber.NewError(fiber.StatusBadRequest, "order is required")
	}
	note, err := GetLocal[service.NoteService](c, constants.NoteService).OrderPages(GetLocal[string](c, "userId"), c.Params("noteId"), body.Order)
	return sendNotePages(c, note, err)
}

func sendNotePages(c fiber.Ctx, note models.Note, err error) error {
	switch {
	case err == nil:
		return c.JSON(mappers.ConvertNoteDtoFromModel(&note, c))
	case errors.Is(err, service.ErrNoSheet):
		return fiber.NewError(fiber.StatusUnsupportedMediaType, err.Error())
	case errors.Is(err, service.ErrBrokenPDF):
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, service.ErrPageOrder):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case note.Id == "":
		return fiber.NewError(fiber.StatusNotFound, "note not found")
	}
	log.Errorf("store pages of note %q: %v", c.Params("noteId"), err)
	return fiber.NewError(fiber.StatusInternalServerError, "pages not stored")
}
