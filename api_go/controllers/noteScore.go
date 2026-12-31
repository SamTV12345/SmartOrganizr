package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"
	"errors"
	"io"
	"mime/multipart"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func noteScoreService(c fiber.Ctx) *service.NoteScoreService {
	return GetLocal[*service.NoteScoreService](c, constants.NoteScoreService)
}

func mapNoteScoreError(err error) error {
	switch {
	case errors.Is(err, service.ErrScoreNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrScoreBusy):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, service.ErrScoreUnavailable):
		return fiber.NewError(fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, service.ErrScoreNoInput), errors.Is(err, service.ErrScoreTooMany), errors.Is(err, service.ErrScoreFileType), errors.Is(err, service.ErrScoreInvalid):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return fiber.NewError(fiber.StatusInternalServerError, err.Error())
}

// GetNoteScore godoc
// @Summary  Recognized notes of a piece as MusicXML, with the status of the recognition
// @Tags     elements
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200  {object}  dto.NoteScoreDto
// @Router   /v1/elements/notes/{noteId}/score [get]
func GetNoteScore(c fiber.Ctx) error {
	out, err := noteScoreService(c).Get(GetLocal[string](c, "userId"), c.Params("noteId"))
	if err != nil {
		return mapNoteScoreError(err)
	}
	return c.JSON(out)
}

// PostNoteScore godoc
// @Summary  Start reading the notes from photos
// @Tags     elements
// @Accept   mpfd
// @Param    noteId  path      string  true   "Note ID"
// @Param    files   formData  file    true   "Pages in order (JPEG or PNG)"
// @Success  202
// @Router   /v1/elements/notes/{noteId}/score [post]
func PostNoteScore(c fiber.Ctx) error {
	files, err := uploadedFiles(c)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := noteScoreService(c).Start(GetLocal[string](c, "userId"), c.Params("noteId"), files); err != nil {
		return mapNoteScoreError(err)
	}
	return c.SendStatus(fiber.StatusAccepted)
}

func uploadedFiles(c fiber.Ctx) ([][]byte, error) {
	if !strings.HasPrefix(c.Get(fiber.HeaderContentType), fiber.MIMEMultipartForm) {
		return nil, nil
	}
	form, err := c.MultipartForm()
	if err != nil {
		return nil, err
	}
	files := make([][]byte, 0, len(form.File["files"]))
	for _, header := range form.File["files"] {
		data, err := readUpload(header)
		if err != nil {
			return nil, err
		}
		files = append(files, data)
	}
	return files, nil
}

func readUpload(header *multipart.FileHeader) ([]byte, error) {
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// PutNoteScore godoc
// @Summary  Replace the recognized notes of a piece with a corrected version
// @Tags     elements
// @Accept   json
// @Param    noteId  path  string                 true  "Note ID"
// @Param    score   body  dto.NoteScorePutDto    true  "Corrected MusicXML"
// @Success  204
// @Router   /v1/elements/notes/{noteId}/score [put]
func PutNoteScore(c fiber.Ctx) error {
	var body dto.NoteScorePutDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := noteScoreService(c).Correct(GetLocal[string](c, "userId"), c.Params("noteId"), body.MusicXML); err != nil {
		return mapNoteScoreError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// DeleteNoteScore godoc
// @Summary  Remove the recognized notes of a piece
// @Tags     elements
// @Param    noteId  path  string  true  "Note ID"
// @Success  204
// @Router   /v1/elements/notes/{noteId}/score [delete]
func DeleteNoteScore(c fiber.Ctx) error {
	if err := noteScoreService(c).Delete(GetLocal[string](c, "userId"), c.Params("noteId")); err != nil {
		return mapNoteScoreError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
