package domain

import (
	"api_go/kernel"
	"api_go/platform/fault"
)

// The check whether enough of every section come, see docs/lineup-check.md.

type LineupStatus string

const (
	LineupUnchecked LineupStatus = "" // the section has no minimum
	LineupOK        LineupStatus = "OK"
	LineupUnsure    LineupStatus = "UNSURE" // enough if those without an answer come
	LineupMissing   LineupStatus = "MISSING"
)

const (
	Absent Status = "ABSENT" // said to be away
	Open   Status = "OPEN"   // has not said anything
)

type SectionLineup struct {
	Section              Section
	Yes, Maybe, Open, No int
	Status               LineupStatus
	Answers              map[kernel.UserID]Status
}

type Lineup struct {
	Event    Event
	Sections []SectionLineup
	// Unassigned is how many members have no section and are not part of the check.
	Unassigned int
}

var ErrLineupCancelled = fault.New(fault.Invalid, "a cancelled event has no lineup check")

func statusOf(minimum *int, yes, maybe, open int) LineupStatus {
	switch {
	case minimum == nil:
		return LineupUnchecked
	case yes >= *minimum:
		return LineupOK
	case yes+maybe+open >= *minimum:
		return LineupUnsure
	}
	return LineupMissing
}

// Lineup counts every member once in their own section. An event of a section only covers it.
func (e Event) Lineup(sections []Section, roster []Member, answers []Answer, absences AbsentMembers) Lineup {
	lineup := Lineup{Event: e, Sections: make([]SectionLineup, 0, len(sections))}
	index := map[kernel.SectionID]int{}
	for _, section := range sections {
		if e.Section == "" || e.Section == section.ID {
			index[section.ID] = len(lineup.Sections)
			lineup.Sections = append(lineup.Sections, SectionLineup{Section: section, Answers: map[kernel.UserID]Status{}})
		}
	}
	given := byUser(answers)
	for _, member := range roster {
		if member.Section == "" && e.Section == "" {
			lineup.Unassigned++
		}
		i, known := index[member.Section]
		if !known {
			continue
		}
		status := given[member.User].Status
		if status == "" && absences.Away(member.User, e.Start) {
			status = Absent
		}
		lineup.Sections[i].count(member.User, status)
	}
	for i := range lineup.Sections {
		s := &lineup.Sections[i]
		s.Status = statusOf(s.Section.MinLineup, s.Yes, s.Maybe, s.Open)
	}
	return lineup
}

func (s *SectionLineup) count(user kernel.UserID, status Status) {
	switch status {
	case Yes:
		s.Yes++
	case Maybe:
		s.Maybe++
	case No, Absent:
		s.No++
	default:
		status = Open
		s.Open++
	}
	s.Answers[user] = status
}
