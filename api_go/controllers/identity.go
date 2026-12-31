package controllers

import (
	"api_go/auth"
	"api_go/controllers/dto"
	"api_go/identity/domain"
	"api_go/identity/services"
	"api_go/kernel"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// Identity is the HTTP side of the users.
type Identity struct {
	Users *services.Users
	// BaseURL is the address of this server for the links it hands out.
	BaseURL string
}

func userDto(user domain.User) dto.User {
	out := dto.User{
		UserId: string(user.ID), Username: user.Username, SideBarCollapsed: user.SidebarCollapsed, Email: user.Email,
		Firstname: user.Firstname, Lastname: user.Lastname, TelephoneNumber: user.Phone,
	}
	if len(user.Picture) > 0 {
		// The size changes with the picture, so browsers do not show an old one.
		link := "/public/users/" + out.UserId + "/" + strconv.Itoa(len(user.Picture)) + ".png"
		out.ProfilePicUrl = &link
	}
	return out
}

// SyncUser godoc
// @Summary  Sync the authenticated user from Keycloak claims (creates if missing)
// @Tags     users
// @Success  200
// @Router   /v1/users [put]
func (h Identity) SyncUser(c fiber.Ctx) error {
	claims := GetLocal[*auth.Claims](c, "claims")
	err := h.Users.SignIn(c.Context(), domain.User{
		ID: user(c), Username: claims.Username, Email: claims.Email, Firstname: claims.GivenName, Lastname: claims.FamilyName,
	})
	if err != nil {
		return problem(c, err)
	}
	return c.SendStatus(fiber.StatusOK)
}

// GetUser godoc
// @Summary  Get the currently authenticated user (by token)
// @Tags     users
// @Produce  json
// @Success  200  {object} dto.User
// @Failure  404  {object} map[string]string
// @Router   /v1/users/token [get]
func (h Identity) GetUser(c fiber.Ctx) error {
	return h.GetUserProfile(c)
}

// GetUserProfile godoc
// @Summary  Get current user's profile
// @Tags     users
// @Produce  json
// @Success  200  {object} dto.User
// @Router   /v1/users/me [get]
func (h Identity) GetUserProfile(c fiber.Ctx) error {
	me, err := h.Users.Get(c.Context(), user(c))
	return answer(c, userDto(me), err)
}

// UploadProfile godoc
// @Summary  Upload a profile picture (raw image body)
// @Tags     users
// @Accept   octet-stream
// @Produce  json
// @Param    userId  path  string  true  "User ID"
// @Success  200  {object} dto.User
// @Failure  404  {object} map[string]string
// @Router   /v1/users/{userId}/profile [post]
func (h Identity) UploadProfile(c fiber.Ctx) error {
	me, err := h.Users.SetPicture(c.Context(), user(c), c.BodyRaw())
	return answer(c, userDto(me), err)
}

// DeleteProfilePic godoc
// @Summary  Delete the profile picture of a user
// @Tags     users
// @Param    userId  path  string  true  "User ID"
// @Produce  json
// @Success  200  {object} dto.User
// @Router   /v1/users/{userId}/profile [delete]
func (h Identity) DeleteProfilePic(c fiber.Ctx) error {
	me, err := h.Users.SetPicture(c.Context(), user(c), nil)
	return answer(c, userDto(me), err)
}

// GetUserImage godoc
// @Summary  Public access to a user's profile image
// @Tags     public
// @Produce  png
// @Param    userId  path  string  true  "User ID"
// @Param    image   path  string  true  "Image identifier"
// @Success  200  {file} file
// @Router   /public/users/{userId}/{image}.png [get]
func (h Identity) GetUserImage(c fiber.Ctx) error {
	picture, err := h.Users.Picture(c.Context(), kernel.UserID(c.Params("userId")))
	if err != nil {
		return problem(c, err)
	}
	return c.Send(picture)
}

// UpdateUser godoc
// @Summary  Update the current user's profile fields
// @Tags     users
// @Accept   json
// @Produce  json
// @Param    userId  path  string                true  "User ID"
// @Param    body    body  dto.UserPatchDto      true  "User patch payload"
// @Success  200     {object} dto.User
// @Failure  400     {object} map[string]string
// @Failure  404     {object} map[string]string
// @Failure  500     {object} map[string]string
// @Router   /v1/users/{userId} [patch]
func (h Identity) UpdateUser(c fiber.Ctx) error {
	in, err := body[dto.UserPatchDto](c)
	if err != nil {
		return err
	}
	me, err := h.Users.ChangeProfile(c.Context(), domain.User{
		ID: user(c), Username: in.Username, Firstname: in.Firstname, Lastname: in.Lastname, Email: in.Email,
		Phone: in.TelephoneNumber, SidebarCollapsed: in.SideBarCollapsed,
	})
	return answer(c, userDto(me), err)
}

// RotateCalendarToken godoc
// @Summary  Generate (or rotate) the personal calendar feed token. Calling this again replaces the previous token, which invalidates any previously subscribed feed URL.
// @Tags     users
// @Produce  json
// @Success  200  {object} dto.CalendarTokenDto
// @Failure  500  {object} map[string]string
// @Router   /v1/users/calendar-token [post]
func (h Identity) RotateCalendarToken(c fiber.Ctx) error {
	token, err := h.Users.NewFeedToken(c.Context(), user(c))
	return answer(c, h.calendar(token), err)
}

func (h Identity) calendar(token string) dto.CalendarTokenDto {
	return dto.CalendarTokenDto{Token: token, URL: strings.TrimSuffix(h.BaseURL, "/") + "/public/calendar/" + token + ".ics"}
}

// GetCalendarToken godoc
// @Summary  Get the current calendar feed token and subscription URL
// @Tags     users
// @Produce  json
// @Success  200  {object} dto.CalendarTokenDto
// @Failure  404  {object} map[string]string
// @Router   /v1/users/calendar-token [get]
func (h Identity) GetCalendarToken(c fiber.Ctx) error {
	token, err := h.Users.FeedToken(c.Context(), user(c))
	return answer(c, h.calendar(token), err)
}
