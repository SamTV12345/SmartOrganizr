package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"
	"errors"

	"github.com/gofiber/fiber/v3"
)

func noteTempoService(c fiber.Ctx) *service.NoteTempoService {
	svc := GetLocal[service.NoteTempoService](c, constants.NoteTempoService)
	return &svc
}

func mapNoteTempoError(err error) error {
	switch {
	case errors.Is(err, service.ErrNoteTempoQuota):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, service.ErrNoteTempoKey), errors.Is(err, service.ErrNoteTempoValue):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return fiber.NewError(fiber.StatusInternalServerError, err.Error())
}

// GetNoteTempo godoc
// @Summary  Get the caller's metronome tempo for a PDF (tempo is missing when none is saved)
// @Tags     noteTempo
// @Produce  json
// @Param    key  query  string  true  "PDF key: note id or part:<club>:<score>:<part>"
// @Success  200  {object}  dto.NoteTempoDto
// @Router   /v1/note-tempo [get]
func GetNoteTempo(c fiber.Ctx) error {
	out, err := noteTempoService(c).Get(GetLocal[string](c, "userId"), c.Query("key"))
	if err != nil {
		return mapNoteTempoError(err)
	}
	return c.JSON(out)
}

// PutNoteTempo godoc
// @Summary  Save the caller's metronome tempo for a PDF
// @Tags     noteTempo
// @Accept   json
// @Param    body  body  dto.NoteTempoPutDto  true  "Tempo"
// @Success  204
// @Router   /v1/note-tempo [put]
func PutNoteTempo(c fiber.Ctx) error {
	var body dto.NoteTempoPutDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := noteTempoService(c).Save(GetLocal[string](c, "userId"), body); err != nil {
		return mapNoteTempoError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
