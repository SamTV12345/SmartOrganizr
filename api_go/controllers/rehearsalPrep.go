package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"

	"github.com/gofiber/fiber/v3"
)

func rehearsalPrepService(c fiber.Ctx) *service.RehearsalPrepService {
	svc := GetLocal[service.RehearsalPrepService](c, constants.RehearsalPrepService)
	return &svc
}

// ListRehearsalHints godoc
// @Summary  List the practice hints of a club event for the caller
// @Tags     rehearsal-prep
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints [get]
func ListRehearsalHints(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	hints, err := rehearsalPrepService(c).List(c.Params("clubId"), userID, c.Params("eventId"))
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(hints)
}

// CreateRehearsalHint godoc
// @Summary  Add a practice hint (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    body     body  dto.RehearsalHintUpsertDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints [post]
func CreateRehearsalHint(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	var body dto.RehearsalHintUpsertDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	hints, err := rehearsalPrepService(c).Create(c.Params("clubId"), userID, c.Params("eventId"), body)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(hints)
}

// ReorderRehearsalHints godoc
// @Summary  Reorder the practice hints (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    body     body  dto.RehearsalHintOrderDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/order [put]
func ReorderRehearsalHints(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	var body dto.RehearsalHintOrderDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	hints, err := rehearsalPrepService(c).Reorder(c.Params("clubId"), userID, c.Params("eventId"), body.IDs)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(hints)
}

// UpdateRehearsalHint godoc
// @Summary  Edit a practice hint (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Param    body     body  dto.RehearsalHintUpsertDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId} [put]
func UpdateRehearsalHint(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	var body dto.RehearsalHintUpsertDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	hints, err := rehearsalPrepService(c).Update(c.Params("clubId"), userID, c.Params("eventId"), c.Params("hintId"), body)
	if err != nil {
		return mapServiceError(err)
	}
	return c.JSON(hints)
}

// DeleteRehearsalHint godoc
// @Summary  Delete a practice hint (manager only)
// @Tags     rehearsal-prep
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId} [delete]
func DeleteRehearsalHint(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	if err := rehearsalPrepService(c).Delete(c.Params("clubId"), userID, c.Params("eventId"), c.Params("hintId")); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// SetRehearsalHintPracticed godoc
// @Summary  Set or clear the caller's own private "practiced" tick
// @Tags     rehearsal-prep
// @Accept   json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Param    body     body  dto.RehearsalHintPracticedDto  true  "Payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId}/practiced [put]
func SetRehearsalHintPracticed(c fiber.Ctx) error {
	userID := GetLocal[string](c, "userId")
	var body dto.RehearsalHintPracticedDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := rehearsalPrepService(c).SetPracticed(c.Params("clubId"), userID, c.Params("eventId"), c.Params("hintId"), body.Practiced); err != nil {
		return mapServiceError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
