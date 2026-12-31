package domain

import (
	"context"
	"time"

	"api_go/kernel"
)

// How often members come to past events that were not cancelled.

const defaultWindow = 90

func StatsWindow(days int) int {
	if days <= 0 {
		return defaultWindow
	}
	return days
}

// Count has two numbers: of all time and of the last days.
type Count struct{ Total, Window int }

func (c *Count) add(other Count) { c.Total += other.Total; c.Window += other.Window }

// EventCounts says how many events there were, by section ("" for the whole club), and to
// how many of them each member came.
type EventCounts struct {
	Held     map[kernel.SectionID]Count
	Attended map[kernel.UserID]map[kernel.SectionID]Count
}

type MemberStats struct {
	Member             Member
	Eligible, Attended Count
}

type SectionStats struct {
	Section            kernel.SectionID
	Name               string
	Members            int
	Eligible, Attended Count
}

// Rate is between 0 and 1.
func Rate(attended, eligible int) float64 {
	if eligible <= 0 {
		return 0
	}
	return float64(attended) / float64(eligible)
}

// Stats counts events of the whole club and of a member's own section. Sections add up their members.
func (c EventCounts) Stats(roster []Member) (members []MemberStats, sections []SectionStats) {
	members, sections = make([]MemberStats, 0, len(roster)), []SectionStats{}
	index := map[kernel.SectionID]int{}
	for _, member := range roster {
		stats := MemberStats{Member: member, Eligible: c.Held[""], Attended: c.Attended[member.User][""]}
		if member.Section != "" {
			stats.Eligible.add(c.Held[member.Section])
			stats.Attended.add(c.Attended[member.User][member.Section])
		}
		members = append(members, stats)
		i, known := index[member.Section]
		if !known {
			i = len(sections)
			index[member.Section] = i
			sections = append(sections, SectionStats{Section: member.Section, Name: member.SectionName})
		}
		sections[i].Members++
		sections[i].Eligible.add(stats.Eligible)
		sections[i].Attended.add(stats.Attended)
	}
	return members, sections
}

type Statistics interface {
	Count(ctx context.Context, club kernel.ClubID, windowStart, now time.Time) (EventCounts, error)
}
