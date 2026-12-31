package controllers

import (
	"strings"
	"time"

	"api_go/kernel"

	"github.com/gofiber/fiber/v3"
)

// What all HTTP adapters share: taking requests apart and putting answers together.

func user(c fiber.Ctx) kernel.UserID { return kernel.UserID(GetLocal[string](c, "userId")) }

func club(c fiber.Ctx) kernel.ClubID { return kernel.ClubID(c.Params("clubId")) }

func badRequest(err error) error { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }

// body reads the JSON of a request.
func body[T any](c fiber.Ctx) (value T, err error) {
	if err := c.Bind().Body(&value); err != nil {
		return value, badRequest(err)
	}
	return value, nil
}

func answer(c fiber.Ctx, value any, err error) error {
	if err != nil {
		return problem(c, err)
	}
	return c.JSON(value)
}

// noContent answers a change that has nothing to show.
func noContent(c fiber.Ctx, err error) error {
	if err != nil {
		return problem(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// each turns a list into what is sent, which is [] and never null.
func each[T, U any](items []T, convert func(T) U) []U {
	converted := make([]U, len(items))
	for i, item := range items {
		converted[i] = convert(item)
	}
	return converted
}

func valueOf[T any](value *T) (plain T) {
	if value != nil {
		plain = *value
	}
	return plain
}

func optionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(time.RFC3339)
}

// parseTime reads an optional time; nil and "" are none.
func parseTime(value *string) (*time.Time, error) {
	text := strings.TrimSpace(valueOf(value))
	if text == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

// optional sends an empty text as null.
func optional[T ~string](value T) *string {
	if value == "" {
		return nil
	}
	text := string(value)
	return &text
}
