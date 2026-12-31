package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Item is an instrument, a uniform or another thing the club owns.
type Item struct {
	ID              string
	Club            kernel.ClubID
	Kind            string
	Name            string
	Manufacturer    string
	SerialNumber    string
	InventoryNumber string
	Size            string // only uniforms have one
	ConditionNote   string
	NextMaintenance *time.Time
	Retired         bool
	Loan            *Loan // the one that is open
}

// Loan says who has an item. Dates are days without a time.
type Loan struct {
	ID         string
	Item       string
	User       kernel.UserID // "" if the borrower is not a member
	Borrower   string
	LentOn     time.Time
	DueOn      *time.Time
	ReturnedOn *time.Time
	Note       string
}

const (
	Instrument = "INSTRUMENT"
	Uniform    = "UNIFORM"
	OtherThing = "OTHER"

	DayFormat = "2006-01-02"
)

var (
	ErrItemKind     = fault.New(fault.Invalid, "kind must be INSTRUMENT, UNIFORM or OTHER")
	ErrItemName     = fault.New(fault.Invalid, "name is required")
	ErrItemNotFound = fault.New(fault.NotFound, "not found")
	ErrLoanNotFound = fault.New(fault.NotFound, "not found")
	ErrBorrower     = fault.New(fault.Invalid, "either userId or borrowerName is required")
	ErrBorrowerGone = fault.New(fault.Invalid, "borrower is not a member of this club")
	ErrDueOn        = fault.New(fault.Invalid, "dueOn must not be before lentOn")
	ErrReturnedOn   = fault.New(fault.Invalid, "returnedOn must not be before lentOn")

	// The pages look for these texts.
	ErrNumberTaken     = fault.New(fault.Conflict, "inventory number already in use")
	ErrOnLoan          = fault.New(fault.Conflict, "equipment is on loan")
	ErrRetired         = fault.New(fault.Conflict, "equipment is retired")
	ErrAlreadyReturned = fault.New(fault.Conflict, "loan already returned")
)

// NewItem checks and tidies up what somebody typed.
func NewItem(item Item) (Item, error) {
	switch item.Kind {
	case Instrument, Uniform, OtherThing:
	default:
		return Item{}, ErrItemKind
	}
	for _, text := range []*string{&item.Name, &item.Manufacturer, &item.SerialNumber, &item.InventoryNumber, &item.Size, &item.ConditionNote} {
		*text = strings.TrimSpace(*text)
	}
	if item.Name == "" {
		return Item{}, ErrItemName
	}
	if item.Kind != Uniform {
		item.Size = ""
	}
	return item, nil
}

// ParseDay reads a day; "" is no day.
func ParseDay(field, value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	day, err := time.Parse(DayFormat, value)
	if err != nil {
		return nil, fault.New(fault.Invalid, field+" must be YYYY-MM-DD")
	}
	return &day, nil
}

// ParsePastDay reads a day that has come. One day more is fine, for time zones ahead of
// the server's.
func ParsePastDay(field, value string, now time.Time) (time.Time, error) {
	day, err := ParseDay(field, value)
	if err != nil {
		return time.Time{}, err
	}
	if day == nil {
		return time.Time{}, fault.New(fault.Invalid, field+" is required")
	}
	if day.After(now.UTC().AddDate(0, 0, 1)) {
		return time.Time{}, fault.New(fault.Invalid, field+" must not be in the future")
	}
	return *day, nil
}

// NewLoan needs either a member or the name of somebody else.
func NewLoan(loan Loan) (Loan, error) {
	loan.User, loan.Borrower, loan.Note = kernel.UserID(strings.TrimSpace(string(loan.User))), strings.TrimSpace(loan.Borrower), strings.TrimSpace(loan.Note)
	if (loan.User == "") == (loan.Borrower == "") {
		return Loan{}, ErrBorrower
	}
	if loan.DueOn != nil && loan.DueOn.Before(loan.LentOn) {
		return Loan{}, ErrDueOn
	}
	return loan, nil
}

type Equipment interface {
	Get(ctx context.Context, club kernel.ClubID, id string) (Item, error)
	List(ctx context.Context, club kernel.ClubID) ([]Item, error)
	Create(ctx context.Context, item Item) error
	// Change does not retire an item that is on loan.
	Change(ctx context.Context, item Item) error

	// Lend fails if the item is on loan or retired, also when two lend it at once.
	Lend(ctx context.Context, club kernel.ClubID, loan Loan) error
	Loan(ctx context.Context, club kernel.ClubID, item, id string) (Loan, error)
	Loans(ctx context.Context, club kernel.ClubID, item string) ([]Loan, error)
	Return(ctx context.Context, id string, day time.Time) error
	// Borrowed returns the items the user has or had, each with that loan.
	Borrowed(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]Item, error)
}
