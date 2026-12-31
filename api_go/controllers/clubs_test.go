package controllers

import (
	"slices"
	"testing"

	"api_go/clubs/domain"
)

func TestPermissionsNameOnlyPagesThatExist(t *testing.T) {
	got := permissionsDto(domain.Membership{Role: domain.Leader}).SectionWrite
	pages := []string{"pinnwand", "nachrichten", "dateien", "mitglieder", "rollen", "bearbeiten"}
	for page, may := range got {
		if !slices.Contains(pages, page) || !may {
			t.Errorf("%s: %v", page, may)
		}
	}
	if len(got) != len(pages) {
		t.Errorf("%v", got)
	}
}

func TestSectionLeaderManagesOwnEvents(t *testing.T) {
	leader := permissionsDto(domain.Membership{Role: domain.JustMember, Section: "flutes", LeadsSection: true})
	if !leader.CanManageSectionEvents || leader.CanManageEvents || leader.MySectionID != "flutes" {
		t.Errorf("leader: %+v", leader)
	}
	for _, other := range []domain.Membership{{Role: domain.JustMember, Section: "flutes"}, {Role: domain.JustMember, LeadsSection: true}} {
		if permissionsDto(other).CanManageSectionEvents {
			t.Errorf("%+v must not manage events", other)
		}
	}
}
