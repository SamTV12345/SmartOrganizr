package controllers

import (
	"api_go/constants"
	"api_go/service"
	"errors"

	"github.com/gofiber/fiber/v3"
)

// PostText godoc
// @Summary  Read the printed text on a photo
// @Tags     text
// @Accept   mpfd
// @Produce  json
// @Param    file  formData  file  true  "Photo (JPEG or PNG)"
// @Success  200  {object}  dto.TextDto
// @Router   /v1/text [post]
func PostText(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "no file provided")
	}
	file, err := readUpload(header)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	out, err := GetLocal[*service.TextService](c, constants.TextService).Read(file)
	switch {
	case errors.Is(err, service.ErrTextUnavailable):
		return fiber.NewError(fiber.StatusServiceUnavailable, err.Error())
	case errors.Is(err, service.ErrTextFileType):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case err != nil:
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}
	return c.JSON(out)
}
