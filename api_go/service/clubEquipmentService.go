package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
)

// Conflicts with the current state of an item. The UI matches on these texts.
var (
	ErrEquipmentNumberTaken = errors.New("inventory number already in use")
	ErrEquipmentOnLoan      = errors.New("equipment is on loan")
	ErrEquipmentRetired     = errors.New("equipment is retired")
	ErrLoanAlreadyReturned  = errors.New("loan already returned")
)

const mysqlDuplicateEntry = 1062

func isDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry
}

// ClubEquipmentService manages the club's instruments, uniforms and other
// property (Vereinsinventar). InventoryService is about sheet music instead.
type ClubEquipmentService struct {
	queries *db.Queries
	ctx     context.Context
	members ClubMemberService
}

func NewClubEquipmentService(queries *db.Queries, members ClubMemberService) ClubEquipmentService {
	return ClubEquipmentService{queries: queries, ctx: context.Background(), members: members}
}

func (s *ClubEquipmentService) requireMember(clubID, userID string) error {
	if _, err := s.members.GetRoleInClub(clubID, userID); err != nil {
		return ErrNoClubAccess
	}
	return nil
}

func (s *ClubEquipmentService) requireManager(clubID, userID string) error {
	role, err := s.members.GetRoleInClub(clubID, userID)
	if err != nil {
		return ErrNoClubAccess
	}
	if !canManage(role) {
		return ErrManageForbidden
	}
	return nil
}

// List returns every item with its open loan (manager only).
func (s *ClubEquipmentService) List(clubID, userID string) ([]dto.ClubEquipmentDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListClubEquipment(s.ctx, clubID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ClubEquipmentDto, 0, len(rows))
	for _, r := range rows {
		out = append(out, buildEquipmentDto(db.GetClubEquipmentRow(r)))
	}
	return out, nil
}

// ListMine returns only what the caller has borrowed, open loans first.
func (s *ClubEquipmentService) ListMine(clubID, userID string) ([]dto.MyClubEquipmentLoanDto, error) {
	if err := s.requireMember(clubID, userID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListMyClubEquipmentLoans(s.ctx, db.ListMyClubEquipmentLoansParams{
		ClubID: clubID, UserID: sql.NullString{String: userID, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	out := make([]dto.MyClubEquipmentLoanDto, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.MyClubEquipmentLoanDto{
			ID:              r.ID,
			Kind:            r.Kind,
			Name:            r.Name,
			Manufacturer:    r.Manufacturer.String,
			SerialNumber:    r.SerialNumber.String,
			InventoryNumber: r.InventoryNumber.String,
			Size:            r.Size.String,
			LentOn:          r.LentOn.Format(equipmentDateLayout),
			DueOn:           equipmentDay(r.DueOn),
			ReturnedOn:      equipmentDay(r.ReturnedOn),
		})
	}
	return out, nil
}

// Create adds an item (manager only).
func (s *ClubEquipmentService) Create(clubID, userID string, in dto.ClubEquipmentUpsertDto) (dto.ClubEquipmentDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	params, err := normalizeEquipment(in)
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	params.ID = uuid.NewString()
	params.ClubID = clubID
	if err := s.queries.CreateClubEquipment(s.ctx, params); err != nil {
		if isDuplicateEntry(err) {
			return dto.ClubEquipmentDto{}, ErrEquipmentNumberTaken
		}
		return dto.ClubEquipmentDto{}, err
	}
	return s.getOne(clubID, params.ID)
}

// Update replaces an item's master data. An item on loan cannot be retired.
func (s *ClubEquipmentService) Update(clubID, userID, equipmentID string, in dto.ClubEquipmentUpsertDto) (dto.ClubEquipmentDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	params, err := normalizeEquipment(in)
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if _, err := s.getOne(clubID, equipmentID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if err := s.queries.UpdateClubEquipment(s.ctx, db.UpdateClubEquipmentParams{
		Kind:            params.Kind,
		Name:            params.Name,
		Manufacturer:    params.Manufacturer,
		SerialNumber:    params.SerialNumber,
		InventoryNumber: params.InventoryNumber,
		Size:            params.Size,
		ConditionNote:   params.ConditionNote,
		NextMaintenance: params.NextMaintenance,
		Retired:         params.Retired,
		ID:              equipmentID,
		ClubID:          clubID,
	}); err != nil {
		if isDuplicateEntry(err) {
			return dto.ClubEquipmentDto{}, ErrEquipmentNumberTaken
		}
		return dto.ClubEquipmentDto{}, err
	}
	// The affected-row count cannot tell "refused" from "nothing changed", so
	// read the row back: the statement refuses only to retire an item on loan.
	item, err := s.getOne(clubID, equipmentID)
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if in.Retired && !item.Retired {
		return dto.ClubEquipmentDto{}, ErrEquipmentOnLoan
	}
	return item, nil
}

// Loans returns an item's full loan history (manager only).
func (s *ClubEquipmentService) Loans(clubID, userID, equipmentID string) ([]dto.ClubEquipmentLoanDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return nil, err
	}
	if _, err := s.getOne(clubID, equipmentID); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListClubEquipmentLoans(s.ctx, db.ListClubEquipmentLoansParams{EquipmentID: equipmentID, ClubID: clubID})
	if err != nil {
		return nil, err
	}
	out := make([]dto.ClubEquipmentLoanDto, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.ClubEquipmentLoanDto{
			ID:           r.ID,
			BorrowerName: r.BorrowerName,
			LentOn:       r.LentOn.Format(equipmentDateLayout),
			DueOn:        equipmentDay(r.DueOn),
			ReturnedOn:   equipmentDay(r.ReturnedOn),
			Note:         r.Note.String,
		})
	}
	return out, nil
}

// Lend opens a loan (manager only). The unique key on open loans decides
// between simultaneous requests; the loser gets ErrEquipmentOnLoan.
func (s *ClubEquipmentService) Lend(clubID, userID, equipmentID string, in dto.ClubEquipmentLendDto) (dto.ClubEquipmentDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	params, err := normalizeLoan(in, time.Now())
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if _, err := s.getOne(clubID, equipmentID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if params.UserID.Valid {
		member, err := s.queries.FindClubMemberByClubAndUser(s.ctx, db.FindClubMemberByClubAndUserParams{
			ClubID: clubID, UserID: params.UserID.String,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return dto.ClubEquipmentDto{}, errors.New("borrower is not a member of this club")
		}
		if err != nil {
			return dto.ClubEquipmentDto{}, err
		}
		params.BorrowerName = buildDisplayName(member.User.Firstname.String, member.User.Lastname.String, member.User.Username.String, member.User.ID)
	}
	params.ID = uuid.NewString()
	params.EquipmentID = equipmentID
	params.ClubID = clubID
	rows, err := s.queries.CreateClubEquipmentLoan(s.ctx, params)
	if isDuplicateEntry(err) {
		return dto.ClubEquipmentDto{}, ErrEquipmentOnLoan
	}
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if rows == 0 {
		return dto.ClubEquipmentDto{}, ErrEquipmentRetired
	}
	return s.getOne(clubID, equipmentID)
}

// Return closes an open loan (manager only).
func (s *ClubEquipmentService) Return(clubID, userID, equipmentID, loanID string, in dto.ClubEquipmentReturnDto) (dto.ClubEquipmentDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	returnedOn, err := parsePastEquipmentDate("returnedOn", in.ReturnedOn, time.Now())
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	loan, err := s.queries.GetClubEquipmentLoan(s.ctx, db.GetClubEquipmentLoanParams{ID: loanID, EquipmentID: equipmentID, ClubID: clubID})
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if returnedOn.Before(loan.LentOn) {
		return dto.ClubEquipmentDto{}, errors.New("returnedOn must not be before lentOn")
	}
	rows, err := s.queries.ReturnClubEquipmentLoan(s.ctx, db.ReturnClubEquipmentLoanParams{
		ReturnedOn: sql.NullTime{Time: returnedOn, Valid: true}, ID: loanID,
	})
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	if rows == 0 {
		return dto.ClubEquipmentDto{}, ErrLoanAlreadyReturned
	}
	return s.getOne(clubID, equipmentID)
}

func (s *ClubEquipmentService) getOne(clubID, equipmentID string) (dto.ClubEquipmentDto, error) {
	row, err := s.queries.GetClubEquipment(s.ctx, db.GetClubEquipmentParams{ID: equipmentID, ClubID: clubID})
	if err != nil {
		return dto.ClubEquipmentDto{}, err
	}
	return buildEquipmentDto(row), nil
}

func buildEquipmentDto(r db.GetClubEquipmentRow) dto.ClubEquipmentDto {
	e := r.ClubEquipment
	out := dto.ClubEquipmentDto{
		ID:              e.ID,
		Kind:            e.Kind,
		Name:            e.Name,
		Manufacturer:    e.Manufacturer.String,
		SerialNumber:    e.SerialNumber.String,
		InventoryNumber: e.InventoryNumber.String,
		Size:            e.Size.String,
		ConditionNote:   e.ConditionNote.String,
		NextMaintenance: equipmentDay(e.NextMaintenance),
		Retired:         e.Retired,
	}
	if r.LoanID.Valid {
		out.CurrentLoan = &dto.ClubEquipmentLoanDto{
			ID:           r.LoanID.String,
			BorrowerName: r.BorrowerName.String,
			LentOn:       equipmentDay(r.LentOn),
			DueOn:        equipmentDay(r.DueOn),
			Note:         r.LoanNote.String,
		}
	}
	return out
}
