package controllers

import (
	"errors"

	"api_go/platform/fault"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

var statusOf = map[fault.Kind]int{
	fault.Invalid:       fiber.StatusBadRequest,
	fault.Forbidden:     fiber.StatusForbidden,
	fault.NotFound:      fiber.StatusNotFound,
	fault.Conflict:      fiber.StatusConflict,
	fault.TooLarge:      fiber.StatusRequestEntityTooLarge,
	fault.Unsupported:   fiber.StatusUnsupportedMediaType,
	fault.Unprocessable: fiber.StatusUnprocessableEntity,
	fault.Unavailable:   fiber.StatusServiceUnavailable,
	fault.Unpaid:        fiber.StatusPaymentRequired,
	fault.Outside:       fiber.StatusBadGateway,
}

// problem answers with the status for the kind of an error. What is not meant for users,
// such as a problem with the database, goes to the log only.
func problem(c fiber.Ctx, err error) error {
	if known, ok := errors.AsType[*fiber.Error](err); ok {
		return known // found while taking the request apart
	}
	if status, known := statusOf[fault.KindOf(err)]; known {
		return fiber.NewError(status, err.Error())
	}
	log.Errorf("%s %s: %v", c.Method(), c.Route().Path, err)
	return fiber.NewError(fiber.StatusInternalServerError, "something went wrong")
}
