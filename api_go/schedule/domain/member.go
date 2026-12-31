package domain

import (
	"strings"

	"api_go/kernel"
)

// Member is what events need to know about somebody in the club.
type Member struct {
	User         kernel.UserID
	Name         string
	Email        string
	Section      kernel.SectionID
	SectionName  string
	LeadsSection bool
	Authorized   bool // may see the answers of others where the club wants that
	Manages      bool
}

// MayManage says who may change events of a section. Who leads a section manages its
// events, but never those of the whole club, which concern others.
func (m Member) MayManage(section kernel.SectionID) bool {
	return m.Manages || m.LeadsSection && m.Section != "" && m.Section == section
}

// Concerns says whether the event asks this member to come.
func (e Event) Concerns(m Member) bool { return e.Section == "" || e.Section == m.Section }

// VisibleTo is wider than Concerns: managers see everything.
func (e Event) VisibleTo(m Member) bool { return e.Concerns(m) || m.Manages }

func (e Event) Audience(roster []Member) []Member {
	audience := make([]Member, 0, len(roster))
	for _, member := range roster {
		if e.Concerns(member) {
			audience = append(audience, member)
		}
	}
	return audience
}

// Section of a club as events see it.
type Section struct {
	ID   kernel.SectionID
	Name string
	// MinLineup is nil if nobody checks whether enough come.
	MinLineup *int
}

// Club is what events need to know about it.
type Club struct {
	Name string
	// Feedback and Reason say who sees whether others come, and why not.
	Feedback, Reason Visibility
}

// Visibility is a choice from the settings of the club.
type Visibility string

// Shows says whether viewer may see what another member answered. Everybody sees their own.
// A choice nobody knows shows it to managers only.
func (v Visibility) Shows(viewer, other Member) bool {
	if viewer.User == other.User {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(string(v))) {
	case "", "all", "all-members":
		return true
	case "leaders-and-authorized":
		return viewer.Manages || viewer.Authorized
	case "only-authorized": // not even leaders, who can authorize themselves
		return viewer.Authorized
	case "section":
		return viewer.Manages || viewer.LeadsSection && viewer.Section != "" && viewer.Section == other.Section
	case "self":
		return false
	}
	return viewer.Manages
}
