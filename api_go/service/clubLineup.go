package service

import "time"

// Pure lineup-check logic, see docs/lineup-check.md.

const (
	LineupOK      = "OK"
	LineupUnsure  = "UNSURE"
	LineupMissing = "MISSING"
)

const (
	LineupYes    = "YES"
	LineupMaybe  = "MAYBE"
	LineupNo     = "NO"
	LineupAbsent = "ABSENT"
	LineupOpen   = "OPEN"
)

type LineupSection struct {
	ID        string
	Name      string
	MinLineup *int
}

type LineupMember struct {
	UserID    string
	SectionID string // "" = no section
}

// LineupAbsence covers whole calendar days, both ends included.
type LineupAbsence struct {
	Start time.Time
	End   time.Time
}

type LineupEvent struct {
	SectionID string // "" = whole club
	Start     time.Time
}

type SectionLineup struct {
	Section              LineupSection
	Yes, Maybe, Open, No int
	Status               string            // "" when the section has no minimum
	Answers              map[string]string // user id -> answer
}

// LineupStatus compares a section with its minimum: enough confirmed members,
// still reachable with undecided ones, or out of reach.
func LineupStatus(minLineup *int, yes, maybe, open int) string {
	switch {
	case minLineup == nil:
		return ""
	case yes >= *minLineup:
		return LineupOK
	case yes+maybe+open >= *minLineup:
		return LineupUnsure
	default:
		return LineupMissing
	}
}

// LineupAnswer follows the same rule as ClubAbsenceService.Availability: an
// explicit response always wins, an absence only decides unanswered members.
func LineupAnswer(response string, absences []LineupAbsence, eventStart time.Time) string {
	switch response {
	case LineupYes, LineupMaybe, LineupNo:
		return response
	}
	day := calendarDay(eventStart)
	for _, a := range absences {
		if !day.Before(calendarDay(a.Start)) && !day.After(calendarDay(a.End)) {
			return LineupAbsent
		}
	}
	return LineupOpen
}

func calendarDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// BuildLineup counts every member once in their own section. A section event
// only covers its own section. The second result is the number of members
// without a section (0 for section events, which do not concern them).
func BuildLineup(
	event LineupEvent,
	sections []LineupSection,
	members []LineupMember,
	responses map[string]string,
	absences map[string][]LineupAbsence,
) ([]SectionLineup, int) {
	out := make([]SectionLineup, 0, len(sections))
	index := make(map[string]int, len(sections))
	for _, section := range sections {
		if event.SectionID != "" && section.ID != event.SectionID {
			continue
		}
		index[section.ID] = len(out)
		out = append(out, SectionLineup{Section: section, Answers: map[string]string{}})
	}

	unassigned := 0
	for _, m := range members {
		if m.SectionID == "" {
			if event.SectionID == "" {
				unassigned++
			}
			continue
		}
		i, ok := index[m.SectionID]
		if !ok {
			continue
		}
		answer := LineupAnswer(responses[m.UserID], absences[m.UserID], event.Start)
		out[i].Answers[m.UserID] = answer
		switch answer {
		case LineupYes:
			out[i].Yes++
		case LineupMaybe:
			out[i].Maybe++
		case LineupOpen:
			out[i].Open++
		default:
			out[i].No++
		}
	}
	for i := range out {
		out[i].Status = LineupStatus(out[i].Section.MinLineup, out[i].Yes, out[i].Maybe, out[i].Open)
	}
	return out, unassigned
}
