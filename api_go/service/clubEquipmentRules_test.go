package service

import (
	"api_go/controllers/dto"
	"testing"
	"time"
)

func strp(s string) *string { return &s }

func TestNormalizeEquipment(t *testing.T) {
	got, err := normalizeEquipment(dto.ClubEquipmentUpsertDto{
		Kind: "INSTRUMENT", Name: "  Tuba ", InventoryNumber: strp("  "), SerialNumber: strp(" 4711 "),
		Size: strp("52"), NextMaintenance: strp("2026-03-01"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Tuba" || got.SerialNumber.String != "4711" {
		t.Errorf("values not trimmed: %+v", got)
	}
	if got.InventoryNumber.Valid {
		t.Error("a blank inventory number must become NULL")
	}
	if got.Size.Valid {
		t.Error("only uniforms keep a size")
	}
	if equipmentDay(got.NextMaintenance) != "2026-03-01" {
		t.Errorf("maintenance = %v", got.NextMaintenance)
	}

	uniform, err := normalizeEquipment(dto.ClubEquipmentUpsertDto{Kind: "UNIFORM", Name: "Jacke", Size: strp("52")})
	if err != nil || uniform.Size.String != "52" {
		t.Errorf("uniform size lost: %+v, %v", uniform, err)
	}

	for name, in := range map[string]dto.ClubEquipmentUpsertDto{
		"unknown kind": {Kind: "CAR", Name: "x"},
		"blank name":   {Kind: "OTHER", Name: "  "},
		"bad date":     {Kind: "OTHER", Name: "x", NextMaintenance: strp("01.03.2026")},
	} {
		if _, err := normalizeEquipment(in); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestNormalizeLoan(t *testing.T) {
	now := time.Date(2026, 5, 10, 23, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		in dto.ClubEquipmentLendDto
		ok bool
	}{
		"member":              {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "2026-05-10"}, true},
		"free person":         {dto.ClubEquipmentLendDto{BorrowerName: strp("Oma"), LentOn: "2026-05-01", DueOn: strp("2026-05-01")}, true},
		"ahead by time zone":  {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "2026-05-11"}, true},
		"nobody":              {dto.ClubEquipmentLendDto{BorrowerName: strp(" "), LentOn: "2026-05-10"}, false},
		"member and person":   {dto.ClubEquipmentLendDto{UserID: strp("u1"), BorrowerName: strp("Oma"), LentOn: "2026-05-10"}, false},
		"no date":             {dto.ClubEquipmentLendDto{UserID: strp("u1")}, false},
		"future":              {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "2026-05-12"}, false},
		"due before lent":     {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "2026-05-10", DueOn: strp("2026-05-09")}, false},
		"malformed due date":  {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "2026-05-10", DueOn: strp("bald")}, false},
		"malformed lent date": {dto.ClubEquipmentLendDto{UserID: strp("u1"), LentOn: "gestern"}, false},
	} {
		if _, err := normalizeLoan(tc.in, now); (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, want ok = %v", name, err, tc.ok)
		}
	}
}
