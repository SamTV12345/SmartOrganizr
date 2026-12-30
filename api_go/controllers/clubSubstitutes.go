package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"
	"database/sql"
	"errors"
	"mime"

	"github.com/gofiber/fiber/v3"
)

// maxSubstituteAnswerBody bounds the unauthenticated request body well below the global limit.
const maxSubstituteAnswerBody = 8 * 1024

func clubSubstituteService(c fiber.Ctx) *service.ClubSubstituteService {
	svc := GetLocal[service.ClubSubstituteService](c, constants.ClubSubstituteService)
	return &svc
}

// SubstitutePrivacyHeaders keeps the token in the URL out of referrers, caches and search engines.
func SubstitutePrivacyHeaders(c fiber.Ctx) error {
	c.Set(fiber.HeaderReferrerPolicy, "no-referrer")
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set("X-Robots-Tag", "noindex, nofollow")
	return c.Next()
}

// mapSubstituteError never exposes unexpected errors, since some callers are anonymous.
func mapSubstituteError(err error) error {
	switch {
	case errors.Is(err, service.ErrNoClubAccess), errors.Is(err, service.ErrManageForbidden), errors.Is(err, service.ErrSubstituteAccepted):
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrSubstituteNotFound), errors.Is(err, sql.ErrNoRows):
		return fiber.NewError(fiber.StatusNotFound, "not found")
	case errors.Is(err, service.ErrSubstituteClosed), errors.Is(err, service.ErrSubstituteRevoked):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.Is(err, service.ErrSubstituteInput), errors.Is(err, service.ErrSubstituteEmail), errors.Is(err, service.ErrSubstitutePart),
		errors.Is(err, service.ErrSubstituteAnswer), errors.Is(err, service.ErrSubstituteNoEmail):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrSubstituteMail):
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	default:
		return fiber.NewError(fiber.StatusInternalServerError, "internal error")
	}
}

// ListSubstituteRequests godoc
// @Summary  List the substitute requests of an event (managers only)
// @Tags     club-substitutes
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {array}  dto.SubstituteRequestDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes [get]
func ListSubstituteRequests(c fiber.Ctx) error {
	out, err := clubSubstituteService(c).List(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"))
	if err != nil {
		return mapSubstituteError(err)
	}
	return c.JSON(out)
}

// CreateSubstituteRequest godoc
// @Summary  Ask an external musician for an event; returns the link once and sends no mail
// @Tags     club-substitutes
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                        true  "Club ID"
// @Param    eventId  path  string                        true  "Event ID"
// @Param    body     body  dto.SubstituteRequestPostDto  true  "Request"
// @Success  200      {object}  dto.SubstituteLinkDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes [post]
func CreateSubstituteRequest(c fiber.Ctx) error {
	var body dto.SubstituteRequestPostDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	link, err := clubSubstituteService(c).Create(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), body)
	if err != nil {
		return mapSubstituteError(err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(link)
}

// RenewSubstituteLink godoc
// @Summary  Create a new link for a request; the old one stops working
// @Tags     club-substitutes
// @Produce  json
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  200        {object}  dto.SubstituteLinkDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/link [post]
func RenewSubstituteLink(c fiber.Ctx) error {
	link, err := clubSubstituteService(c).Renew(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), c.Params("requestId"))
	if err != nil {
		return mapSubstituteError(err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(link)
}

// MailSubstituteLink godoc
// @Summary  Mail the current link to the address stored in the request
// @Tags     club-substitutes
// @Accept   json
// @Param    clubId     path  string                 true  "Club ID"
// @Param    eventId    path  string                 true  "Event ID"
// @Param    requestId  path  string                 true  "Request ID"
// @Param    body       body  dto.SubstituteMailDto  true  "Current token"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/mail [post]
func MailSubstituteLink(c fiber.Ctx) error {
	var body dto.SubstituteMailDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if err := clubSubstituteService(c).SendMail(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), c.Params("requestId"), body.Token); err != nil {
		return mapSubstituteError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// RevokeSubstituteRequest godoc
// @Summary  Revoke a request; its link stops working
// @Tags     club-substitutes
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/revoke [post]
func RevokeSubstituteRequest(c fiber.Ctx) error {
	if err := clubSubstituteService(c).Revoke(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), c.Params("requestId")); err != nil {
		return mapSubstituteError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// DeleteSubstituteRequest godoc
// @Summary  Delete a request with all personal data
// @Tags     club-substitutes
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId} [delete]
func DeleteSubstituteRequest(c fiber.Ctx) error {
	if err := clubSubstituteService(c).Delete(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("eventId"), c.Params("requestId")); err != nil {
		return mapSubstituteError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// GetPublicSubstituteRequest godoc
// @Summary  Get a substitute request by its link token
// @Tags     public
// @Produce  json
// @Param    token  path  string  true  "Link token"
// @Success  200    {object}  dto.SubstitutePublicDto
// @Router   /public/substitutes/{token} [get]
func GetPublicSubstituteRequest(c fiber.Ctx) error {
	out, err := clubSubstituteService(c).PublicView(c.Params("token"))
	if err != nil {
		return mapSubstituteError(err)
	}
	return c.JSON(out)
}

// AnswerPublicSubstituteRequest godoc
// @Summary  Accept or decline a substitute request (until the event starts)
// @Tags     public
// @Accept   json
// @Produce  json
// @Param    token  path  string                   true  "Link token"
// @Param    body   body  dto.SubstituteAnswerDto  true  "Answer"
// @Success  200    {object}  dto.SubstitutePublicDto
// @Router   /public/substitutes/{token}/response [put]
func AnswerPublicSubstituteRequest(c fiber.Ctx) error {
	if len(c.Body()) > maxSubstituteAnswerBody {
		return fiber.NewError(fiber.StatusRequestEntityTooLarge, "body too large")
	}
	var body dto.SubstituteAnswerDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	out, err := clubSubstituteService(c).Answer(c.Params("token"), body)
	if err != nil {
		return mapSubstituteError(err)
	}
	return c.JSON(out)
}

// GetPublicSubstitutePartPDF godoc
// @Summary  Download a released part after accepting the request
// @Tags     public
// @Produce  application/pdf
// @Param    token   path  string  true  "Link token"
// @Param    partId  path  string  true  "Part ID"
// @Success  200
// @Router   /public/substitutes/{token}/parts/{partId}/pdf [get]
func GetPublicSubstitutePartPDF(c fiber.Ctx) error {
	filename, content, err := clubSubstituteService(c).PartPDF(c.Params("token"), c.Params("partId"))
	if err != nil {
		return mapSubstituteError(err)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	c.Set(fiber.HeaderContentSecurityPolicy, "default-src 'none'; sandbox")
	return c.Send(content)
}
