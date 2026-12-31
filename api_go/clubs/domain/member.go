package domain

import (
	"context"
	"strings"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Role string

const (
	Leader     Role = "LEITER"
	CoLeader   Role = "CO_LEITER"
	Secretary  Role = "SCHRIFTFUEHRER"
	Treasurer  Role = "SCHATZMEISTER"
	JustMember Role = "MITGLIED"
)

var (
	ErrRole       = fault.New(fault.Invalid, "unsupported role")
	ErrCoLeader   = fault.New(fault.Invalid, "co-leiter cannot assign leiter role")
	ErrLastLeader = fault.New(fault.Conflict, "club requires at least one LEITER; transfer the role first")
	ErrRemoveSelf = fault.New(fault.Invalid, "cannot remove yourself; leave the club instead")
)

func NewRole(name string) (Role, error) {
	role := Role(strings.ToUpper(strings.TrimSpace(name)))
	switch role {
	case Leader, CoLeader, Secretary, Treasurer, JustMember:
		return role, nil
	}
	return "", ErrRole
}

// Manages says whether the role may change what belongs to the club.
func (r Role) Manages() bool { return r == Leader || r == CoLeader }

func (r Role) isBoard() bool { return r.Manages() || r == Secretary || r == Treasurer }

func (r Role) MayInvite() bool { return r.isBoard() }

// Area is a part of the pages of a club.
type Area string

const (
	Board    Area = "pinnwand"
	Messages Area = "nachrichten"
	Files    Area = "dateien"
	Members  Area = "mitglieder"
	Roles    Area = "rollen"
	Settings Area = "bearbeiten"
)

var Areas = []Area{Board, Messages, Files, Members, Roles, Settings}

func (r Role) MayWrite(area Area) bool {
	return r.Manages() || r.isBoard() && (area == Board || area == Messages || area == Members)
}

// Membership is what a user is in a club.
type Membership struct {
	User kernel.UserID
	Role Role
	// Authorized is granted by the leaders, whatever the role, and opens the answers of others.
	Authorized bool
	// Section is "" for members without one.
	Section      kernel.SectionID
	SectionName  string
	LeadsSection bool
}

// ChangeRole checks what the one who asks may do. leaders is how many the club has.
func (m Membership) ChangeRole(by Role, to Role, leaders int) (Membership, error) {
	if !by.Manages() {
		return m, ErrMayNotManage
	}
	if by == CoLeader && to == Leader {
		return m, ErrCoLeader
	}
	if to != Leader {
		if err := m.MayGo(leaders); err != nil {
			return m, err
		}
	}
	m.Role = to
	return m, nil
}

// MayGo makes sure that somebody stays who can lead the club.
func (m Membership) MayGo(leaders int) error {
	if m.Role == Leader && leaders <= 1 {
		return ErrLastLeader
	}
	return nil
}

// Join puts the member into a section. Without a section there is nothing to lead.
func (m Membership) Join(section kernel.SectionID, leads bool) Membership {
	m.Section, m.LeadsSection = section, leads && section != ""
	return m
}

type Memberships interface {
	Get(ctx context.Context, club kernel.ClubID, user kernel.UserID) (Membership, error)
	// Of returns what the user is in every club.
	Of(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]Membership, error)
	List(ctx context.Context, club kernel.ClubID) ([]Membership, error)
	// Add does nothing for somebody who already is a member.
	Add(ctx context.Context, club kernel.ClubID, user kernel.UserID, role Role) error
	// Change and Remove let nobody else change the members of the club meanwhile.
	Change(ctx context.Context, club kernel.ClubID, user kernel.UserID, change func(m Membership, leaders int) (Membership, error)) error
	Remove(ctx context.Context, club kernel.ClubID, user kernel.UserID, may func(m Membership, leaders int) error) error
}

// Person is what the club knows about a user.
type Person struct {
	ID                                   kernel.UserID
	Name                                 string // as shown to others
	Username, Firstname, Lastname, Email string
	Phone                                string
}

type Member struct {
	Membership
	Person Person
}
