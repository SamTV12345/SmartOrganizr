package controllers

import (
	"github.com/gofiber/fiber/v3"
)

// ListClubLineup godoc
// @Summary  Lineup check per section for all upcoming events, without names (managers only)
// @Tags     club-events
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.EventLineupDto
// @Router   /v1/clubs/{clubId}/lineup [get]
func ListClubLineup(c fiber.Ctx) error {
	out, err := clubEventService(c).ListLineup(c.Params("clubId"), GetLocal[string](c, "userId"))
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(out)
}

// GetClubEventLineup godoc
// @Summary  Lineup check of one event including names (managers only)
// @Tags     club-events
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object}  dto.EventLineupDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/lineup [get]
func GetClubEventLineup(c fiber.Ctx) error {
	out, err := clubEventService(c).EventLineup(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"))
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(out)
}
