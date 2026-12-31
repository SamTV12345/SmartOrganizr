package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"

	"github.com/gofiber/fiber/v3"
)

func conductService(c fiber.Ctx) *service.ConductService {
	return GetLocal[*service.ConductService](c, constants.ConductService)
}

// GetConduct godoc
// @Summary  Who leads through the program of an event, and which piece is open
// @Tags     club-event-program
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200  {object}  dto.ConductDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [get]
func GetConduct(c fiber.Ctx) error {
	out, err := conductService(c).Get(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"))
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(out)
}

// PutConduct godoc
// @Summary  Open a piece of the program for everybody (whoever may manage the event)
// @Tags     club-event-program
// @Accept   json
// @Param    clubId   path  string              true  "Club ID"
// @Param    eventId  path  string              true  "Event ID"
// @Param    body     body  dto.ConductLeadDto  true  "The piece"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [put]
func PutConduct(c fiber.Ctx) error {
	var body dto.ConductLeadDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := conductService(c).Lead(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), body.EntryID); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// DeleteConduct godoc
// @Summary  Stop leading through the program
// @Tags     club-event-program
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [delete]
func DeleteConduct(c fiber.Ctx) error {
	if err := conductService(c).Stop(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId")); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
