package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"
	"errors"

	"github.com/gofiber/fiber/v3"
)

func pushService(c fiber.Ctx) *service.PushService {
	return GetLocal[*service.PushService](c, constants.PushService)
}

// GetPushKey godoc
// @Summary  Public key for subscribing to push notifications
// @Tags     push
// @Produce  json
// @Success  200  {object}  dto.PushKeyDto
// @Router   /v1/push/key [get]
func GetPushKey(c fiber.Ctx) error {
	key, err := pushService(c).PublicKey()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(dto.PushKeyDto{PublicKey: key})
}

// PutPushSubscription godoc
// @Summary  Store this device for push notifications or change its choices
// @Tags     push
// @Accept   json
// @Produce  json
// @Param    body  body  dto.PushSubscriptionPutDto  true  "Subscription"
// @Success  200  {object}  dto.PushSubscriptionDto
// @Router   /v1/push/subscriptions [put]
func PutPushSubscription(c fiber.Ctx) error {
	var body dto.PushSubscriptionPutDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	out, err := pushService(c).Subscribe(GetLocal[string](c, "userId"), body)
	if errors.Is(err, service.ErrPushSubscription) {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(out)
}

// DeletePushSubscription godoc
// @Summary  Stop push notifications on a device
// @Tags     push
// @Param    id  path  string  true  "ID from storing the device"
// @Success  204
// @Router   /v1/push/subscriptions/{id} [delete]
func DeletePushSubscription(c fiber.Ctx) error {
	if err := pushService(c).Unsubscribe(GetLocal[string](c, "userId"), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
