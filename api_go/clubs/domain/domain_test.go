package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewItem(t *testing.T) {
	item, err := NewItem(Item{Kind: Instrument, Name: "  Tuba ", InventoryNumber: "  ", SerialNumber: " 4711 ", Size: "52"})
	if err != nil || item.Name != "Tuba" || item.SerialNumber != "4711" || item.InventoryNumber != "" || item.Size != "" {
		t.Errorf("%+v %v", item, err)
	}
	if uniform, err := NewItem(Item{Kind: Uniform, Name: "Jacke", Size: "52"}); err != nil || uniform.Size != "52" {
		t.Errorf("uniforms have a size: %+v %v", uniform, err)
	}
	for want, item := range map[error]Item{ErrItemKind: {Kind: "CAR", Name: "x"}, ErrItemName: {Kind: OtherThing, Name: "  "}} {
		if _, err := NewItem(item); !errors.Is(err, want) {
			t.Errorf("%+v: %v", item, err)
		}
	}
	if _, err := ParseDay("nextMaintenance", "01.03.2026"); err == nil {
		t.Error("a German date must not pass")
	}
}

func TestLoan(t *testing.T) {
	now := time.Date(2026, 5, 10, 23, 0, 0, 0, time.UTC)
	for name, c := range map[string]struct {
		loan      Loan
		lent, due string
		ok        bool
	}{
		"member":             {Loan{User: "u"}, "2026-05-10", "", true},
		"somebody else":      {Loan{Borrower: "Oma"}, "2026-05-01", "2026-05-01", true},
		"ahead by time zone": {Loan{User: "u"}, "2026-05-11", "", true},
		"nobody":             {Loan{Borrower: " "}, "2026-05-10", "", false},
		"both":               {Loan{User: "u", Borrower: "Oma"}, "2026-05-10", "", false},
		"no day":             {Loan{User: "u"}, "", "", false},
		"future":             {Loan{User: "u"}, "2026-05-12", "", false},
		"due too early":      {Loan{User: "u"}, "2026-05-10", "2026-05-09", false},
		"due some day":       {Loan{User: "u"}, "2026-05-10", "bald", false},
		"lent some day":      {Loan{User: "u"}, "gestern", "", false},
	} {
		lent, err := ParsePastDay("lentOn", c.lent, now)
		due, dueErr := ParseDay("dueOn", c.due)
		if err = errors.Join(err, dueErr); err == nil {
			c.loan.LentOn, c.loan.DueOn = lent, due
			_, err = NewLoan(c.loan)
		}
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWhoManages(t *testing.T) {
	for role, want := range map[Role]struct{ manages, invites, files bool }{
		Leader: {true, true, true}, CoLeader: {true, true, true},
		Secretary: {false, true, false}, Treasurer: {false, true, false}, JustMember: {},
	} {
		if role.Manages() != want.manages || role.MayInvite() != want.invites || role.MayWrite(Files) != want.files {
			t.Errorf("%s: %v %v %v", role, role.Manages(), role.MayInvite(), role.MayWrite(Files))
		}
	}
	if Secretary.MayWrite(Roles) || !Secretary.MayWrite(Board) || JustMember.MayWrite(Board) {
		t.Error("the board writes on the pinboard but gives no roles")
	}
}

func TestClubKeepsLeader(t *testing.T) {
	leader, member := Membership{User: "l", Role: Leader}, Membership{User: "m", Role: JustMember}
	for name, c := range map[string]struct {
		who     Membership
		by, to  Role
		leaders int
		want    error
	}{
		"the last one steps down":        {leader, Leader, JustMember, 1, ErrLastLeader},
		"one of two steps down":          {leader, Leader, JustMember, 2, nil},
		"the last one stays":             {leader, Leader, Leader, 1, nil},
		"a co-leader promotes to leader": {member, CoLeader, Leader, 1, ErrCoLeader},
		"a co-leader gives another role": {member, CoLeader, Treasurer, 1, nil},
		"a treasurer gives roles":        {member, Treasurer, CoLeader, 1, ErrMayNotManage},
	} {
		if _, err := c.who.ChangeRole(c.by, c.to, c.leaders); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if m := member.Join("", true); m.LeadsSection {
		t.Error("nobody leads without a section")
	}
}

func TestInvitation(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	invitation := NewInvitation("t", "c", "Eva@Example.org", "u", now)
	accepted := invitation
	accepted.AcceptedAt = &now
	if invitation.Open(now) != nil || !invitation.IsFor(" eva@example.org ") || invitation.IsFor("other@example.org") {
		t.Error("the invited person can accept")
	}
	if err := invitation.Open(now.Add(invitationLasts + time.Second)); !errors.Is(err, ErrInvitationExpired) {
		t.Errorf("expired: %v", err)
	}
	if err := accepted.Open(now); !errors.Is(err, ErrInvitationAccepted) {
		t.Errorf("accepted: %v", err)
	}
	if got := NormalizeEmails([]string{" A@x.de", "a@x.de", "", "b@x.de"}); len(got) != 2 {
		t.Errorf("%v", got)
	}
}
