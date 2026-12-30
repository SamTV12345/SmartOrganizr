package controllers

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/service"
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

func clubEquipmentService(c fiber.Ctx) *service.ClubEquipmentService {
	svc := GetLocal[service.ClubEquipmentService](c, constants.ClubEquipmentService)
	return &svc
}

func mapEquipmentError(err error) error {
	log.Errorf("club equipment: %v", err)
	if errors.Is(err, service.ErrEquipmentNumberTaken) ||
		errors.Is(err, service.ErrEquipmentOnLoan) ||
		errors.Is(err, service.ErrEquipmentRetired) ||
		errors.Is(err, service.ErrLoanAlreadyReturned) {
		return fiber.NewError(fiber.StatusConflict, err.Error())
	}
	return mapServiceError(err)
}

// ListClubEquipment godoc
// @Summary  List the club's equipment with open loans (manager only)
// @Tags     club-equipment
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment [get]
func ListClubEquipment(c fiber.Ctx) error {
	items, err := clubEquipmentService(c).List(c.Params("clubId"), GetLocal[string](c, "userId"))
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(items)
}

// ListMyClubEquipment godoc
// @Summary  List what the caller has borrowed from the club
// @Tags     club-equipment
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.MyClubEquipmentLoanDto
// @Router   /v1/clubs/{clubId}/equipment/mine [get]
func ListMyClubEquipment(c fiber.Ctx) error {
	loans, err := clubEquipmentService(c).ListMine(c.Params("clubId"), GetLocal[string](c, "userId"))
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(loans)
}

// CreateClubEquipment godoc
// @Summary  Add an item to the club's equipment (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                      true  "Club ID"
// @Param    body    body  dto.ClubEquipmentUpsertDto  true  "Item"
// @Success  200     {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment [post]
func CreateClubEquipment(c fiber.Ctx) error {
	var body dto.ClubEquipmentUpsertDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	item, err := clubEquipmentService(c).Create(c.Params("clubId"), GetLocal[string](c, "userId"), body)
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(item)
}

// UpdateClubEquipment godoc
// @Summary  Update or retire an item (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                      true  "Club ID"
// @Param    equipmentId  path  string                      true  "Equipment ID"
// @Param    body         body  dto.ClubEquipmentUpsertDto  true  "Item"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId} [put]
func UpdateClubEquipment(c fiber.Ctx) error {
	var body dto.ClubEquipmentUpsertDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	item, err := clubEquipmentService(c).Update(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("equipmentId"), body)
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(item)
}

// ListClubEquipmentLoans godoc
// @Summary  List an item's loan history (manager only)
// @Tags     club-equipment
// @Produce  json
// @Param    clubId       path  string  true  "Club ID"
// @Param    equipmentId  path  string  true  "Equipment ID"
// @Success  200          {array}  dto.ClubEquipmentLoanDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans [get]
func ListClubEquipmentLoans(c fiber.Ctx) error {
	loans, err := clubEquipmentService(c).Loans(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("equipmentId"))
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(loans)
}

// LendClubEquipment godoc
// @Summary  Lend an item (manager only); 409 if it is already on loan or retired
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                    true  "Club ID"
// @Param    equipmentId  path  string                    true  "Equipment ID"
// @Param    body         body  dto.ClubEquipmentLendDto  true  "Loan"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans [post]
func LendClubEquipment(c fiber.Ctx) error {
	var body dto.ClubEquipmentLendDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	item, err := clubEquipmentService(c).Lend(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("equipmentId"), body)
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(item)
}

// ReturnClubEquipment godoc
// @Summary  Record the return of an item (manager only)
// @Tags     club-equipment
// @Accept   json
// @Produce  json
// @Param    clubId       path  string                      true  "Club ID"
// @Param    equipmentId  path  string                      true  "Equipment ID"
// @Param    loanId       path  string                      true  "Loan ID"
// @Param    body         body  dto.ClubEquipmentReturnDto  true  "Return"
// @Success  200          {object}  dto.ClubEquipmentDto
// @Router   /v1/clubs/{clubId}/equipment/{equipmentId}/loans/{loanId}/return [post]
func ReturnClubEquipment(c fiber.Ctx) error {
	var body dto.ClubEquipmentReturnDto
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	item, err := clubEquipmentService(c).Return(c.Params("clubId"), GetLocal[string](c, "userId"), c.Params("equipmentId"), c.Params("loanId"), body)
	if err != nil {
		return mapEquipmentError(err)
	}
	return c.JSON(item)
}
