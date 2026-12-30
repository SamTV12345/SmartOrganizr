package dto

// Equipment is the club's property register (Vereinsinventar). All dates are
// plain calendar days in the form YYYY-MM-DD.

// ClubEquipmentLoanDto is one loan of an item, open or returned.
type ClubEquipmentLoanDto struct {
	ID           string `json:"id"`
	BorrowerName string `json:"borrowerName"`
	LentOn       string `json:"lentOn"`
	DueOn        string `json:"dueOn,omitempty"`
	ReturnedOn   string `json:"returnedOn,omitempty"`
	Note         string `json:"note,omitempty"`
}

// ClubEquipmentDto is one item as managers see it, with its open loan if any.
type ClubEquipmentDto struct {
	ID              string                `json:"id"`
	Kind            string                `json:"kind" enums:"INSTRUMENT,UNIFORM,OTHER"`
	Name            string                `json:"name"`
	Manufacturer    string                `json:"manufacturer,omitempty"`
	SerialNumber    string                `json:"serialNumber,omitempty"`
	InventoryNumber string                `json:"inventoryNumber,omitempty"`
	Size            string                `json:"size,omitempty"`
	ConditionNote   string                `json:"conditionNote,omitempty"`
	NextMaintenance string                `json:"nextMaintenance,omitempty"`
	Retired         bool                  `json:"retired"`
	CurrentLoan     *ClubEquipmentLoanDto `json:"currentLoan,omitempty"`
}

// ClubEquipmentUpsertDto is the manager's create/update payload.
type ClubEquipmentUpsertDto struct {
	Kind            string  `json:"kind" validate:"required" enums:"INSTRUMENT,UNIFORM,OTHER"`
	Name            string  `json:"name" validate:"required"`
	Manufacturer    *string `json:"manufacturer"`
	SerialNumber    *string `json:"serialNumber"`
	InventoryNumber *string `json:"inventoryNumber"`
	Size            *string `json:"size"`
	ConditionNote   *string `json:"conditionNote"`
	NextMaintenance *string `json:"nextMaintenance"`
	Retired         bool    `json:"retired"`
}

// ClubEquipmentLendDto lends an item to a club member (userId) or to anyone
// else (borrowerName) — exactly one of the two.
type ClubEquipmentLendDto struct {
	UserID       *string `json:"userId"`
	BorrowerName *string `json:"borrowerName"`
	LentOn       string  `json:"lentOn" validate:"required"`
	DueOn        *string `json:"dueOn"`
	Note         *string `json:"note"`
}

// ClubEquipmentReturnDto closes a loan.
type ClubEquipmentReturnDto struct {
	ReturnedOn string `json:"returnedOn" validate:"required"`
}

// MyClubEquipmentLoanDto is a member's view of their own loan. It leaves out
// the managers' notes on the item and the loan.
type MyClubEquipmentLoanDto struct {
	ID              string `json:"id"`
	Kind            string `json:"kind" enums:"INSTRUMENT,UNIFORM,OTHER"`
	Name            string `json:"name"`
	Manufacturer    string `json:"manufacturer,omitempty"`
	SerialNumber    string `json:"serialNumber,omitempty"`
	InventoryNumber string `json:"inventoryNumber,omitempty"`
	Size            string `json:"size,omitempty"`
	LentOn          string `json:"lentOn"`
	DueOn           string `json:"dueOn,omitempty"`
	ReturnedOn      string `json:"returnedOn,omitempty"`
}
