package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const equipmentDateLayout = "2006-01-02"

const (
	equipmentInstrument = "INSTRUMENT"
	equipmentUniform    = "UNIFORM"
	equipmentOther      = "OTHER"
)

// trimmedOrNull stores blank input as NULL, which also keeps items without an
// inventory number out of the unique key.
func trimmedOrNull(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	s := strings.TrimSpace(*v)
	return sql.NullString{String: s, Valid: s != ""}
}

func parseEquipmentDate(field string, v *string) (sql.NullTime, error) {
	s := trimmedOrNull(v)
	if !s.Valid {
		return sql.NullTime{}, nil
	}
	t, err := time.Parse(equipmentDateLayout, s.String)
	if err != nil {
		return sql.NullTime{}, errors.New(field + " must be YYYY-MM-DD")
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

// parsePastEquipmentDate requires a day that is not in the future. One day of
// tolerance covers clients whose time zone is ahead of the server's.
func parsePastEquipmentDate(field, v string, now time.Time) (time.Time, error) {
	t, err := parseEquipmentDate(field, &v)
	if err != nil {
		return time.Time{}, err
	}
	if !t.Valid {
		return time.Time{}, errors.New(field + " is required")
	}
	if t.Time.After(now.UTC().AddDate(0, 0, 1)) {
		return time.Time{}, errors.New(field + " must not be in the future")
	}
	return t.Time, nil
}

// normalizeEquipment validates the payload; ID and ClubID are left to the caller.
func normalizeEquipment(in dto.ClubEquipmentUpsertDto) (db.CreateClubEquipmentParams, error) {
	switch in.Kind {
	case equipmentInstrument, equipmentUniform, equipmentOther:
	default:
		return db.CreateClubEquipmentParams{}, errors.New("kind must be INSTRUMENT, UNIFORM or OTHER")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return db.CreateClubEquipmentParams{}, errors.New("name is required")
	}
	maintenance, err := parseEquipmentDate("nextMaintenance", in.NextMaintenance)
	if err != nil {
		return db.CreateClubEquipmentParams{}, err
	}
	out := db.CreateClubEquipmentParams{
		Kind:            in.Kind,
		Name:            name,
		Manufacturer:    trimmedOrNull(in.Manufacturer),
		SerialNumber:    trimmedOrNull(in.SerialNumber),
		InventoryNumber: trimmedOrNull(in.InventoryNumber),
		ConditionNote:   trimmedOrNull(in.ConditionNote),
		NextMaintenance: maintenance,
		Retired:         in.Retired,
	}
	// Only uniforms have a size.
	if in.Kind == equipmentUniform {
		out.Size = trimmedOrNull(in.Size)
	}
	return out, nil
}

// normalizeLoan validates everything about a loan that needs no database.
func normalizeLoan(in dto.ClubEquipmentLendDto, now time.Time) (db.CreateClubEquipmentLoanParams, error) {
	userID := trimmedOrNull(in.UserID)
	borrower := trimmedOrNull(in.BorrowerName)
	if userID.Valid == borrower.Valid {
		return db.CreateClubEquipmentLoanParams{}, errors.New("either userId or borrowerName is required")
	}
	lentOn, err := parsePastEquipmentDate("lentOn", in.LentOn, now)
	if err != nil {
		return db.CreateClubEquipmentLoanParams{}, err
	}
	dueOn, err := parseEquipmentDate("dueOn", in.DueOn)
	if err != nil {
		return db.CreateClubEquipmentLoanParams{}, err
	}
	if dueOn.Valid && dueOn.Time.Before(lentOn) {
		return db.CreateClubEquipmentLoanParams{}, errors.New("dueOn must not be before lentOn")
	}
	return db.CreateClubEquipmentLoanParams{
		UserID:       userID,
		BorrowerName: borrower.String,
		LentOn:       lentOn,
		DueOn:        dueOn,
		Note:         trimmedOrNull(in.Note),
	}, nil
}

func equipmentDay(v sql.NullTime) string {
	if !v.Valid {
		return ""
	}
	return v.Time.Format(equipmentDateLayout)
}
