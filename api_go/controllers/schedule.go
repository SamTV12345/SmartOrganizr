package controllers

import (
	"api_go/controllers/dto"
	"api_go/kernel"
	"api_go/schedule/domain"
	"api_go/schedule/ical"
	"api_go/schedule/services"
	"context"
	"errors"
	"mime"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Schedule is the HTTP side of events and everything around them.
type Schedule struct {
	Events       *services.Events
	Planning     *services.Planning
	Programs     *services.Programs
	Reminders    *services.Reminders
	Substitutes  *services.Substitutes
	Appointments *services.Appointments
	// FeedOwner tells whose calendar a token opens.
	FeedOwner func(ctx context.Context, token string) (kernel.UserID, error)
	// BaseURL is the address of this server for the links it hands out.
	BaseURL string
}

func event(c fiber.Ctx) kernel.EventID { return kernel.EventID(c.Params("eventId")) }

func eventDto(o domain.Overview) dto.ClubEventDto {
	return dto.ClubEventDto{
		ID: string(o.ID), ClubID: string(o.Club), ClubName: o.ClubName, Summary: o.Title, Description: o.Description, Location: o.Location,
		GeoDateX: o.GeoX, GeoDateY: o.GeoY, EventType: o.Type, StartDate: o.Start.Format(time.RFC3339), EndDate: optionalTime(o.End),
		Cancelled: o.Cancelled, SeriesID: o.Series, SeriesCount: o.SeriesSize, SectionID: string(o.Section), SectionName: o.SectionName,
		MyStatus: string(o.Mine.Status), MyReason: o.Mine.Reason, YesCount: o.Tally.Yes, NoCount: o.Tally.No, MaybeCount: o.Tally.Maybe,
		UndecidedCount: o.Undecided(),
	}
}

// since is the start of a list; everything if the request does not say.
func since(c fiber.Ctx) time.Time {
	if t, err := time.Parse(time.RFC3339, c.Query("since")); err == nil {
		return t
	}
	return time.Unix(0, 0)
}

func eventFrom(c fiber.Ctx) (domain.Event, *domain.Repeat, error) {
	in, err := body[dto.ClubEventUpsertDto](c)
	if err != nil {
		return domain.Event{}, nil, err
	}
	start, err := parseTime(&in.StartDate)
	if err != nil || start == nil {
		return domain.Event{}, nil, domain.ErrEventStart
	}
	end, err := parseTime(in.EndDate)
	if err != nil {
		return domain.Event{}, nil, domain.ErrEventEnd
	}
	out := domain.Event{
		ID: event(c), Club: club(c), Title: in.Summary, Description: valueOf(in.Description), Location: valueOf(in.Location),
		GeoX: in.GeoDateX, GeoY: in.GeoDateY, Type: in.EventType, Start: *start, End: end, Section: kernel.SectionID(valueOf(in.SectionID)),
	}
	if in.Repeat == nil {
		return out, nil, nil
	}
	until, err := parseTime(&in.Repeat.Until)
	if err != nil || until == nil {
		return domain.Event{}, nil, domain.ErrRepeatUntil
	}
	return out, &domain.Repeat{Frequency: in.Repeat.Frequency, Until: *until}, nil
}

// ListClubEvents godoc
// @Summary  List a club's upcoming native events
// @Tags     club-events
// @Produce  json
// @Param    clubId  path   string  true   "Club ID"
// @Param    since   query  string  false  "RFC3339 lower bound"
// @Success  200     {array}  dto.ClubEventDto
// @Router   /v1/clubs/{clubId}/events [get]
func (h Schedule) ListClubEvents(c fiber.Ctx) error {
	events, err := h.Events.List(c.Context(), club(c), user(c), since(c))
	return answer(c, each(events, eventDto), err)
}

// ListMyClubEvents godoc
// @Summary  List native events across all of the caller's clubs
// @Tags     club-events
// @Produce  json
// @Param    since  query  string  false  "RFC3339 lower bound"
// @Success  200    {array}  dto.ClubEventDto
// @Router   /v1/club-events [get]
func (h Schedule) ListMyClubEvents(c fiber.Ctx) error {
	events, err := h.Events.Mine(c.Context(), user(c), since(c))
	return answer(c, each(events, eventDto), err)
}

// CreateClubEvent godoc
// @Summary  Create a native club event
// @Tags     club-events
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                  true  "Club ID"
// @Param    body    body  dto.ClubEventUpsertDto   true  "Event payload"
// @Success  200     {object} dto.ClubEventDto
// @Router   /v1/clubs/{clubId}/events [post]
func (h Schedule) CreateClubEvent(c fiber.Ctx) error {
	in, repeat, err := eventFrom(c)
	if err != nil {
		return problem(c, err)
	}
	created, err := h.Events.Create(c.Context(), user(c), in, repeat)
	return answer(c, eventDto(created), err)
}

// GetClubEvent godoc
// @Summary  Get a single native club event
// @Tags     club-events
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object} dto.ClubEventDto
// @Router   /v1/clubs/{clubId}/events/{eventId} [get]
func (h Schedule) GetClubEvent(c fiber.Ctx) error {
	found, err := h.Events.Get(c.Context(), club(c), user(c), event(c))
	return answer(c, eventDto(found), err)
}

// UpdateClubEvent godoc
// @Summary  Update a native club event
// @Tags     club-events
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                  true  "Club ID"
// @Param    eventId  path  string                  true  "Event ID"
// @Param    body     body  dto.ClubEventUpsertDto   true  "Event payload"
// @Success  200      {object} dto.ClubEventDto
// @Router   /v1/clubs/{clubId}/events/{eventId} [put]
func (h Schedule) UpdateClubEvent(c fiber.Ctx) error {
	in, _, err := eventFrom(c)
	if err != nil {
		return problem(c, err)
	}
	changed, err := h.Events.Change(c.Context(), user(c), in)
	return answer(c, eventDto(changed), err)
}

// CancelClubEvent godoc
// @Summary  Soft-cancel a native club event
// @Tags     club-events
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/cancel [post]
func (h Schedule) CancelClubEvent(c fiber.Ctx) error {
	return noContent(c, h.Events.Cancel(c.Context(), club(c), user(c), event(c)))
}

// ReinstateClubEvent godoc
// @Summary  Undo the cancellation of a native club event
// @Tags     club-events
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  204
// @Failure  403  {object}  dto.Error  "neither club manager nor leader of the event's section"
// @Router   /v1/clubs/{clubId}/events/{eventId}/reinstate [post]
func (h Schedule) ReinstateClubEvent(c fiber.Ctx) error {
	return noContent(c, h.Events.Reinstate(c.Context(), club(c), user(c), event(c)))
}

// DeleteClubEvent godoc
// @Summary  Delete a native club event
// @Tags     club-events
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId} [delete]
func (h Schedule) DeleteClubEvent(c fiber.Ctx) error {
	return noContent(c, h.Events.Delete(c.Context(), club(c), user(c), event(c)))
}

// DeleteClubEventSeries godoc
// @Summary  Delete all occurrences of the event's series
// @Tags     club-events
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID (any occurrence of the series)"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/series [delete]
func (h Schedule) DeleteClubEventSeries(c fiber.Ctx) error {
	return noContent(c, h.Events.DeleteSeries(c.Context(), club(c), user(c), event(c)))
}

// RespondToClubEvent godoc
// @Summary  Upsert the caller's RSVP to a club event
// @Tags     club-events
// @Accept   json
// @Param    clubId   path  string                    true  "Club ID"
// @Param    eventId  path  string                    true  "Event ID"
// @Param    body     body  dto.ClubEventResponseDto   true  "Response payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/response [put]
func (h Schedule) RespondToClubEvent(c fiber.Ctx) error {
	in, err := body[dto.ClubEventResponseDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Events.Answer(c.Context(), club(c), user(c), event(c), in.Status, valueOf(in.Reason)))
}

// GetClubEventAttendance godoc
// @Summary  Get the visibility-filtered attendance matrix
// @Tags     club-events
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object} dto.AttendanceDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/attendance [get]
func (h Schedule) GetClubEventAttendance(c fiber.Ctx) error {
	attendance, err := h.Events.Attendance(c.Context(), club(c), user(c), event(c))
	return answer(c, dto.AttendanceDto{
		EventID: string(event(c)), YesCount: attendance.Tally.Yes, NoCount: attendance.Tally.No, MaybeCount: attendance.Tally.Maybe,
		UndecidedCount: attendance.Undecided,
		Rows: each(attendance.Rows, func(r domain.AttendanceRow) dto.AttendanceRowDto {
			return dto.AttendanceRowDto{UserID: string(r.Member.User), DisplayName: r.Member.Name, Status: string(r.Status), Reason: r.Reason}
		}),
	}, err)
}

// GetClubEventAvailability godoc
// @Summary  Inferred expected attendance for an event derived from absences
// @Tags     club-absence
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object} dto.EventAvailabilityDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/availability [get]
func (h Schedule) GetClubEventAvailability(c fiber.Ctx) error {
	members, err := h.Planning.Availability(c.Context(), club(c), user(c), event(c))
	out := dto.EventAvailabilityDto{EventID: string(event(c)), TotalCount: len(members)}
	out.Rows = each(members, func(a domain.Availability) dto.EventAvailabilityRowDto {
		if a.Available {
			out.ExpectedCount++
		}
		return dto.EventAvailabilityRowDto{
			UserID: string(a.Member.User), DisplayName: a.Member.Name, Available: a.Available, Source: a.Source, Status: string(a.Status),
		}
	})
	return answer(c, out, err)
}

// ListClubLineup godoc
// @Summary  Lineup check per section for all upcoming events, without names (managers only)
// @Tags     club-events
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.EventLineupDto
// @Router   /v1/clubs/{clubId}/lineup [get]
func (h Schedule) ListClubLineup(c fiber.Ctx) error {
	lineups, err := h.Planning.Lineups(c.Context(), club(c), user(c))
	return answer(c, each(lineups, lineupDto), err)
}

func lineupDto(l domain.Lineup) dto.EventLineupDto {
	return dto.EventLineupDto{
		EventID: string(l.Event.ID), UnassignedCount: l.Unassigned,
		Sections: each(l.Sections, func(s domain.SectionLineup) dto.LineupSectionDto {
			return dto.LineupSectionDto{
				SectionID: string(s.Section.ID), SectionName: s.Section.Name, MinLineup: s.Section.MinLineup, YesCount: s.Yes, MaybeCount: s.Maybe,
				OpenCount: s.Open, NoCount: s.No, Status: string(s.Status),
			}
		}),
	}
}

// GetClubEventLineup godoc
// @Summary  Lineup check of one event including names (managers only)
// @Tags     club-events
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object}  dto.EventLineupDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/lineup [get]
func (h Schedule) GetClubEventLineup(c fiber.Ctx) error {
	lineup, err := h.Planning.Lineup(c.Context(), club(c), user(c), event(c))
	out := lineupDto(lineup.Lineup)
	out.NamesHidden = lineup.Hidden
	for i, section := range lineup.Sections {
		out.Sections[i].Members = each(lineup.Members[section.Section.ID], func(m domain.Member) dto.LineupMemberDto {
			return dto.LineupMemberDto{UserID: string(m.User), DisplayName: m.Name, Answer: string(section.Answers[m.User])}
		})
	}
	return answer(c, out, err)
}

// GetClubAttendanceStats godoc
// @Summary  Per-member and per-section attendance rates for a club
// @Tags     clubs
// @Produce  json
// @Param    clubId      path   string  true   "Club ID"
// @Param    windowDays  query  int     false  "Recent-window size in days (default 90)"
// @Success  200         {object}  dto.AttendanceStatsDto
// @Router   /v1/clubs/{clubId}/stats/attendance [get]
func (h Schedule) GetClubAttendanceStats(c fiber.Ctx) error {
	days, _ := strconv.Atoi(c.Query("windowDays"))
	stats, err := h.Planning.Stats(c.Context(), club(c), user(c), days)
	return answer(c, statsDto(stats), err)
}

func statsDto(stats services.Stats) dto.AttendanceStatsDto {
	return dto.AttendanceStatsDto{
		WindowDays: stats.Days,
		Members: each(stats.Members, func(m domain.MemberStats) dto.MemberAttendanceDto {
			return dto.MemberAttendanceDto{
				UserID: string(m.Member.User), DisplayName: m.Member.Name, SectionID: string(m.Member.Section), SectionName: m.Member.SectionName,
				EligibleTotal: m.Eligible.Total, AttendedTotal: m.Attended.Total, RateTotal: domain.Rate(m.Attended.Total, m.Eligible.Total),
				EligibleWindow: m.Eligible.Window, AttendedWindow: m.Attended.Window, RateWindow: domain.Rate(m.Attended.Window, m.Eligible.Window),
			}
		}),
		Sections: each(stats.Sections, func(s domain.SectionStats) dto.SectionAttendanceDto {
			return dto.SectionAttendanceDto{
				SectionID: string(s.Section), SectionName: s.Name, MemberCount: s.Members,
				EligibleTotal: s.Eligible.Total, AttendedTotal: s.Attended.Total, RateTotal: domain.Rate(s.Attended.Total, s.Eligible.Total),
				EligibleWindow: s.Eligible.Window, AttendedWindow: s.Attended.Window, RateWindow: domain.Rate(s.Attended.Window, s.Eligible.Window),
			}
		}),
	}
}

// ListMyClubAbsences godoc
// @Summary  List the caller's own absences in a club
// @Tags     club-absence
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubAbsenceDto
// @Router   /v1/clubs/{clubId}/absences [get]
func (h Schedule) ListMyClubAbsences(c fiber.Ctx) error {
	absences, err := h.Planning.MyAbsences(c.Context(), club(c), user(c))
	return answer(c, each(absences, absenceDto), err)
}

func absenceDto(a domain.Absence) dto.ClubAbsenceDto {
	return dto.ClubAbsenceDto{
		ID: a.ID, ClubID: string(a.Club), UserID: string(a.User), StartDate: a.From.Format(domain.DayFormat), EndDate: a.To.Format(domain.DayFormat),
		Reason: a.Reason, CreatedAt: a.CreatedAt.Format(time.RFC3339),
	}
}

// ListClubAbsences godoc
// @Summary  List all members' absences (managers only)
// @Tags     club-absence
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubAbsenceDto
// @Router   /v1/clubs/{clubId}/absences/overview [get]
func (h Schedule) ListClubAbsences(c fiber.Ctx) error {
	absences, err := h.Planning.Absences(c.Context(), club(c), user(c))
	return answer(c, each(absences, func(a services.NamedAbsence) dto.ClubAbsenceDto {
		out := absenceDto(a.Absence)
		out.DisplayName = a.Name
		return out
	}), err)
}

// CreateClubAbsence godoc
// @Summary  Declare an absence range for the caller
// @Tags     club-absence
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                     true  "Club ID"
// @Param    body    body  dto.ClubAbsenceUpsertDto   true  "Absence payload"
// @Success  200     {object} dto.ClubAbsenceDto
// @Router   /v1/clubs/{clubId}/absences [post]
func (h Schedule) CreateClubAbsence(c fiber.Ctx) error {
	in, err := body[dto.ClubAbsenceUpsertDto](c)
	if err != nil {
		return err
	}
	absence, err := h.Planning.Report(c.Context(), club(c), user(c), in.StartDate, in.EndDate, valueOf(in.Reason))
	return answer(c, absenceDto(absence), err)
}

// DeleteClubAbsence godoc
// @Summary  Delete one of the caller's own absences
// @Tags     club-absence
// @Param    clubId     path  string  true  "Club ID"
// @Param    absenceId  path  string  true  "Absence ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/absences/{absenceId} [delete]
func (h Schedule) DeleteClubAbsence(c fiber.Ctx) error {
	return noContent(c, h.Planning.Withdraw(c.Context(), club(c), user(c), c.Params("absenceId")))
}

// GetClubEventProgram godoc
// @Summary  Get the ordered program (setlist) of a club event
// @Tags     club-event-program
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {array}  dto.ClubEventProgramEntryDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/program [get]
func (h Schedule) GetClubEventProgram(c fiber.Ctx) error {
	program, err := h.Programs.Get(c.Context(), club(c), user(c), event(c))
	return answer(c, each(program, entryDto), err)
}

func entryDto(e domain.Entry) dto.ClubEventProgramEntryDto {
	return dto.ClubEventProgramEntryDto{
		ID: e.ID, NoteID: optional(e.Note), Title: e.Title, Position: e.Position, DurationMinutes: e.Minutes, NoteText: e.Text, ScoreID: optional(e.Score),
	}
}

// ReplaceClubEventProgram godoc
// @Summary  Replace the whole ordered program of a club event
// @Tags     club-event-program
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                          true  "Club ID"
// @Param    eventId  path  string                          true  "Event ID"
// @Param    body     body  dto.ClubEventProgramReplaceDto   true  "Ordered program entries"
// @Success  200      {array}  dto.ClubEventProgramEntryDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/program [put]
func (h Schedule) ReplaceClubEventProgram(c fiber.Ctx) error {
	in, err := body[dto.ClubEventProgramReplaceDto](c)
	if err != nil {
		return err
	}
	program, err := h.Programs.Replace(c.Context(), club(c), user(c), event(c), each(in.Entries, func(e dto.ClubEventProgramEntryDto) domain.Entry {
		return domain.Entry{
			Title: e.Title, Note: kernel.NoteID(valueOf(e.NoteID)), Score: kernel.ScoreID(valueOf(e.ScoreID)), Minutes: e.DurationMinutes, Text: e.NoteText,
		}
	}))
	return answer(c, each(program, entryDto), err)
}

// GetClubEventPlaylist godoc
// @Summary  Get the event program resolved to the caller's own notes (play mode)
// @Tags     club-event-program
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {array}  dto.ClubEventPlaylistItemDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/program/playlist [get]
func (h Schedule) GetClubEventPlaylist(c fiber.Ctx) error {
	items, err := h.Programs.Playlist(c.Context(), club(c), user(c), event(c))
	return answer(c, each(items, playlistDto), err)
}

func playlistDto(i domain.PlaylistItem) dto.ClubEventPlaylistItemDto {
	out := dto.ClubEventPlaylistItemDto{
		EntryID: i.ID, Title: i.Title, Position: i.Position, NoteText: i.Text, NoteID: optional(i.Own), PdfAvailable: i.Playable,
		Match: string(i.Match), ScoreID: optional(i.Score),
	}
	if i.Part != nil {
		out.PartID, out.PartName = optional(i.Part.ID), &i.Part.Name
	}
	if len(i.Parts) > 0 {
		out.Parts = each(i.Parts, func(p domain.ScorePart) dto.ClubEventPlaylistPartDto {
			return dto.ClubEventPlaylistPartDto{ID: string(p.ID), Name: p.Name, OwnSection: p.OwnSection}
		})
	}
	return out
}

// GetClubEventGemaWorkList godoc
// @Summary  Get the event program as a work list for a GEMA report (manager only)
// @Tags     club-event-program
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object}  dto.GemaWorkListDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/program/gema [get]
func (h Schedule) GetClubEventGemaWorkList(c fiber.Ctx) error {
	list, err := h.Programs.Works(c.Context(), club(c), user(c), event(c))
	return answer(c, dto.GemaWorkListDto{
		ClubName: list.Club, EventName: list.Event.Title, Date: list.Event.Start.Format(time.RFC3339), Location: list.Event.Location,
		Works: each(list.Works, func(w domain.Work) dto.GemaWorkDto {
			return dto.GemaWorkDto{
				EntryID: w.Entry.ID, Position: w.Entry.Position + 1, Title: w.Entry.Title, Composer: optional(w.Composer), Arranger: optional(w.Arranger),
				DurationMinutes: w.Minutes, Source: w.Source, Missing: w.Missing,
			}
		}),
	}, err)
}

// GetConduct godoc
// @Summary  Who leads through the program of an event, and which piece is open
// @Tags     club-event-program
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200  {object}  dto.ConductDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [get]
func (h Schedule) GetConduct(c fiber.Ctx) error {
	conduct, err := h.Programs.Conduct(c.Context(), club(c), user(c), event(c))
	return answer(c, dto.ConductDto{
		Active: conduct.Active, Mine: conduct.Mine, MayConduct: conduct.MayConduct, Name: conduct.Name, EntryID: conduct.Entry,
	}, err)
}

// PutConduct godoc
// @Summary  Open a piece of the program for everybody (whoever may manage the event)
// @Tags     club-event-program
// @Accept   json
// @Param    clubId   path  string              true  "Club ID"
// @Param    eventId  path  string              true  "Event ID"
// @Param    body     body  dto.ConductLeadDto  true  "The piece"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [put]
func (h Schedule) PutConduct(c fiber.Ctx) error {
	in, err := body[dto.ConductLeadDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Programs.Lead(c.Context(), club(c), user(c), event(c), in.EntryID))
}

// DeleteConduct godoc
// @Summary  Stop leading through the program
// @Tags     club-event-program
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/conduct [delete]
func (h Schedule) DeleteConduct(c fiber.Ctx) error {
	return noContent(c, h.Programs.Rest(c.Context(), club(c), user(c), event(c)))
}

// ListRehearsalHints godoc
// @Summary  List the practice hints of a club event for the caller
// @Tags     rehearsal-prep
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints [get]
func (h Schedule) ListRehearsalHints(c fiber.Ctx) error {
	hints, err := h.Programs.Hints(c.Context(), club(c), user(c), event(c))
	return answer(c, each(hints, hintDto), err)
}

func hintDto(h services.MemberHint) dto.RehearsalHintDto {
	out := dto.RehearsalHintDto{
		ID: h.ID, ScoreID: optional(h.Score), Title: h.Title, SectionID: optional(h.Section), SectionName: optional(h.SectionName),
		BarFrom: h.BarFrom, BarTo: h.BarTo, Text: h.Text, Position: h.Position, ForMe: h.ForMe, Practiced: h.Practiced, PartID: optional(h.Part),
	}
	if h.Start > 0 {
		out.PlayStart = &h.Start
	}
	return out
}

func hintFrom(c fiber.Ctx) (domain.Hint, error) {
	in, err := body[dto.RehearsalHintUpsertDto](c)
	return domain.Hint{
		ID: c.Params("hintId"), Event: event(c), Score: kernel.ScoreID(strings.TrimSpace(valueOf(in.ScoreID))), Title: in.Title,
		Section: kernel.SectionID(strings.TrimSpace(valueOf(in.SectionID))), BarFrom: in.BarFrom, BarTo: in.BarTo, Text: in.Text,
	}, err
}

// CreateRehearsalHint godoc
// @Summary  Add a practice hint (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    body     body  dto.RehearsalHintUpsertDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints [post]
func (h Schedule) CreateRehearsalHint(c fiber.Ctx) error {
	hint, err := hintFrom(c)
	if err != nil {
		return err
	}
	hints, err := h.Programs.AddHint(c.Context(), club(c), user(c), hint)
	return answer(c, each(hints, hintDto), err)
}

// UpdateRehearsalHint godoc
// @Summary  Edit a practice hint (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Param    body     body  dto.RehearsalHintUpsertDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId} [put]
func (h Schedule) UpdateRehearsalHint(c fiber.Ctx) error {
	hint, err := hintFrom(c)
	if err != nil {
		return err
	}
	hints, err := h.Programs.ChangeHint(c.Context(), club(c), user(c), hint)
	return answer(c, each(hints, hintDto), err)
}

// ReorderRehearsalHints godoc
// @Summary  Reorder the practice hints (manager only)
// @Tags     rehearsal-prep
// @Accept   json
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    body     body  dto.RehearsalHintOrderDto  true  "Payload"
// @Success  200  {array}  dto.RehearsalHintDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/order [put]
func (h Schedule) ReorderRehearsalHints(c fiber.Ctx) error {
	in, err := body[dto.RehearsalHintOrderDto](c)
	if err != nil {
		return err
	}
	hints, err := h.Programs.SortHints(c.Context(), club(c), user(c), event(c), in.IDs)
	return answer(c, each(hints, hintDto), err)
}

// DeleteRehearsalHint godoc
// @Summary  Delete a practice hint (manager only)
// @Tags     rehearsal-prep
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId} [delete]
func (h Schedule) DeleteRehearsalHint(c fiber.Ctx) error {
	return noContent(c, h.Programs.DeleteHint(c.Context(), club(c), user(c), event(c), c.Params("hintId")))
}

// SetRehearsalHintPracticed godoc
// @Summary  Set or clear the caller's own private "practiced" tick
// @Tags     rehearsal-prep
// @Accept   json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Param    hintId   path  string  true  "Hint ID"
// @Param    body     body  dto.RehearsalHintPracticedDto  true  "Payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/rehearsal-hints/{hintId}/practiced [put]
func (h Schedule) SetRehearsalHintPracticed(c fiber.Ctx) error {
	in, err := body[dto.RehearsalHintPracticedDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Programs.Practise(c.Context(), club(c), user(c), event(c), c.Params("hintId"), in.Practiced))
}

// GetClubReminderSettings godoc
// @Summary  Automatic reminders for open event responses (hoursBefore null = off)
// @Tags     club-reminders
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {object}  dto.ClubReminderSettingsDto
// @Router   /v1/clubs/{clubId}/reminder-settings [get]
func (h Schedule) GetClubReminderSettings(c fiber.Ctx) error {
	hours, err := h.Reminders.Hours(c.Context(), club(c), user(c))
	return answer(c, dto.ClubReminderSettingsDto{HoursBefore: hours}, err)
}

// UpdateClubReminderSettings godoc
// @Summary  Turn automatic reminders on (hours before the event) or off (null)
// @Tags     club-reminders
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                       true  "Club ID"
// @Param    body    body  dto.ClubReminderSettingsDto  true  "Settings"
// @Success  200     {object}  dto.ClubReminderSettingsDto
// @Router   /v1/clubs/{clubId}/reminder-settings [put]
func (h Schedule) UpdateClubReminderSettings(c fiber.Ctx) error {
	in, err := body[dto.ClubReminderSettingsDto](c)
	if err != nil {
		return err
	}
	err = h.Reminders.SetHours(c.Context(), club(c), user(c), in.HoursBefore)
	return answer(c, in, err)
}

// RemindOpenResponses godoc
// @Summary  Remind every member who has not answered this event yet (12 h cooldown per member)
// @Tags     club-reminders
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {object}  dto.ClubRemindResultDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/remind [post]
func (h Schedule) RemindOpenResponses(c fiber.Ctx) error {
	sent, err := h.Reminders.Remind(c.Context(), club(c), user(c), event(c))
	return answer(c, dto.ClubRemindResultDto{Sent: sent}, err)
}

// ListSubstituteRequests godoc
// @Summary  List the substitute requests of an event (managers only)
// @Tags     club-substitutes
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    eventId  path  string  true  "Event ID"
// @Success  200      {array}  dto.SubstituteRequestDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes [get]
func (h Schedule) ListSubstituteRequests(c fiber.Ctx) error {
	requests, err := h.Substitutes.List(c.Context(), club(c), user(c), event(c))
	return answer(c, each(requests, func(r services.RequestView) dto.SubstituteRequestDto {
		return dto.SubstituteRequestDto{
			ID: r.ID, Name: r.Name, Instrument: r.Instrument, Email: optional(r.Email), Message: optional(r.Message), Status: string(r.Status),
			Comment: optional(r.Comment), RespondedAt: optional(optionalTime(r.RespondedAt)), CreatedAt: r.CreatedAt.Format(time.RFC3339),
			Parts: each(r.Opens, openPartDto),
		}
	}), err)
}

func openPartDto(p domain.ArchivePart) dto.SubstitutePartDto {
	return dto.SubstitutePartDto{ID: string(p.ID), Name: p.Name, ScoreTitle: p.ScoreTitle}
}

func (h Schedule) sendLink(c fiber.Ctx, link services.Link, err error) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return answer(c, dto.SubstituteLinkDto{
		RequestID: link.Request, Token: link.Token, URL: strings.TrimRight(h.BaseURL, "/") + "/ui/substitute/" + link.Token,
	}, err)
}

// CreateSubstituteRequest godoc
// @Summary  Ask an external musician for an event; returns the link once and sends no mail
// @Tags     club-substitutes
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                        true  "Club ID"
// @Param    eventId  path  string                        true  "Event ID"
// @Param    body     body  dto.SubstituteRequestPostDto  true  "Request"
// @Success  200      {object}  dto.SubstituteLinkDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes [post]
func (h Schedule) CreateSubstituteRequest(c fiber.Ctx) error {
	in, err := body[dto.SubstituteRequestPostDto](c)
	if err != nil {
		return err
	}
	link, err := h.Substitutes.Ask(c.Context(), club(c), user(c), domain.Request{
		Event: event(c), Name: in.Name, Instrument: in.Instrument, Email: in.Email, Message: in.Message,
		Parts: each(in.PartIDs, func(id string) kernel.PartID { return kernel.PartID(id) }),
	})
	return h.sendLink(c, link, err)
}

// RenewSubstituteLink godoc
// @Summary  Create a new link for a request; the old one stops working
// @Tags     club-substitutes
// @Produce  json
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  200        {object}  dto.SubstituteLinkDto
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/link [post]
func (h Schedule) RenewSubstituteLink(c fiber.Ctx) error {
	link, err := h.Substitutes.Renew(c.Context(), club(c), user(c), event(c), c.Params("requestId"))
	return h.sendLink(c, link, err)
}

// MailSubstituteLink godoc
// @Summary  Mail the current link to the address stored in the request
// @Tags     club-substitutes
// @Accept   json
// @Param    clubId     path  string                 true  "Club ID"
// @Param    eventId    path  string                 true  "Event ID"
// @Param    requestId  path  string                 true  "Request ID"
// @Param    body       body  dto.SubstituteMailDto  true  "Current token"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/mail [post]
func (h Schedule) MailSubstituteLink(c fiber.Ctx) error {
	in, err := body[dto.SubstituteMailDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Substitutes.Mail(c.Context(), club(c), user(c), event(c), c.Params("requestId"), in.Token))
}

// RevokeSubstituteRequest godoc
// @Summary  Revoke a request; its link stops working
// @Tags     club-substitutes
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId}/revoke [post]
func (h Schedule) RevokeSubstituteRequest(c fiber.Ctx) error {
	return noContent(c, h.Substitutes.Revoke(c.Context(), club(c), user(c), event(c), c.Params("requestId")))
}

// DeleteSubstituteRequest godoc
// @Summary  Delete a request with all personal data
// @Tags     club-substitutes
// @Param    clubId     path  string  true  "Club ID"
// @Param    eventId    path  string  true  "Event ID"
// @Param    requestId  path  string  true  "Request ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/events/{eventId}/substitutes/{requestId} [delete]
func (h Schedule) DeleteSubstituteRequest(c fiber.Ctx) error {
	return noContent(c, h.Substitutes.Delete(c.Context(), club(c), user(c), event(c), c.Params("requestId")))
}

// GetPublicSubstituteRequest godoc
// @Summary  Get a substitute request by its link token
// @Tags     public
// @Produce  json
// @Param    token  path  string  true  "Link token"
// @Success  200    {object}  dto.SubstitutePublicDto
// @Router   /public/substitutes/{token} [get]
func (h Schedule) GetPublicSubstituteRequest(c fiber.Ctx) error {
	view, err := h.Substitutes.Show(c.Context(), c.Params("token"))
	return answer(c, publicDto(view), err)
}

func publicDto(v services.PublicView) dto.SubstitutePublicDto {
	return dto.SubstitutePublicDto{
		ClubName: v.Club, Summary: v.Event.Title, StartDate: v.Event.Start.Format(time.RFC3339), EndDate: optional(optionalTime(v.Event.End)),
		Location: optional(v.Event.Location), Instrument: v.Instrument, Message: optional(v.Message), Cancelled: v.Event.Cancelled,
		CanAnswer: v.CanAnswer, Status: string(v.Status), Comment: optional(v.Comment), PartCount: len(v.Request.Parts), Parts: each(v.Opens, openPartDto),
	}
}

// maxPublicAnswer is far below what users may send, since nobody has logged in here.
const maxPublicAnswer = 8 * 1024

// AnswerPublicSubstituteRequest godoc
// @Summary  Accept or decline a substitute request (until the event starts)
// @Tags     public
// @Accept   json
// @Produce  json
// @Param    token  path  string                   true  "Link token"
// @Param    body   body  dto.SubstituteAnswerDto  true  "Answer"
// @Success  200    {object}  dto.SubstitutePublicDto
// @Router   /public/substitutes/{token}/response [put]
func (h Schedule) AnswerPublicSubstituteRequest(c fiber.Ctx) error {
	if len(c.Body()) > maxPublicAnswer {
		return fiber.NewError(fiber.StatusRequestEntityTooLarge, "body too large")
	}
	in, err := body[dto.SubstituteAnswerDto](c)
	if err != nil {
		return err
	}
	view, err := h.Substitutes.Answer(c.Context(), c.Params("token"), in.Status, in.Comment)
	return answer(c, publicDto(view), err)
}

// GetPublicSubstitutePartPDF godoc
// @Summary  Download a released part after accepting the request
// @Tags     public
// @Produce  application/pdf
// @Param    token   path  string  true  "Link token"
// @Param    partId  path  string  true  "Part ID"
// @Success  200
// @Router   /public/substitutes/{token}/parts/{partId}/pdf [get]
func (h Schedule) GetPublicSubstitutePartPDF(c fiber.Ctx) error {
	name, content, err := h.Substitutes.PDF(c.Context(), c.Params("token"), part(c))
	if err != nil {
		return problem(c, err)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	c.Set(fiber.HeaderContentSecurityPolicy, "default-src 'none'; sandbox")
	return c.Send(content)
}

// GetEvents godoc
// @Summary  List events for a user since a given date
// @Tags     events
// @Produce  json
// @Param    userId  path   string  true   "User ID (must match authenticated user)"
// @Param    since   query  string  false  "Earliest event date (RFC3339)"
// @Success  200     {array}  dto.Event
// @Failure  400     {object} map[string]string
// @Failure  403     {object} map[string]string
// @Router   /v1/events/{userId} [get]
func (h Schedule) GetEvents(c fiber.Ctx) error {
	if kernel.UserID(c.Params("userId")) != user(c) {
		return fiber.NewError(fiber.StatusForbidden, "You are not allowed to access other users events")
	}
	from := time.Now()
	if text := c.Query("since"); text != "" {
		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			return badRequest(err)
		}
		from = parsed
	}
	appointments, err := h.Appointments.Of(c.Context(), user(c), from)
	return answer(c, each(appointments, func(a domain.Appointment) dto.Event {
		title, status := a.Status()
		return dto.Event{
			UId: a.UID, Summary: title, Url: a.URL, GeoDateX: a.GeoX, GeoDateY: a.GeoY, Location: a.Location, TzId: a.Zone,
			Description: a.Description, StartDate: a.Start, EndDate: a.End, Status: int(status),
		}
	}), err)
}

// GetKonzertmeisterUrl godoc
// @Summary  Get the configured Konzertmeister iCal URL
// @Tags     users
// @Produce  json
// @Param    userId  path  string  true  "User ID"
// @Success  200     {object} dto.IcalSyncDto
// @Failure  404     {object} map[string]string
// @Failure  500     {object} map[string]string
// @Router   /v1/users/{userId}/konzertmeister-url [get]
func (h Schedule) GetKonzertmeisterUrl(c fiber.Ctx) error {
	subscription, err := h.Appointments.Subscription(c.Context(), user(c))
	return answer(c, dto.IcalSyncDto{Id: subscription.ID, Url: subscription.URL}, err)
}

// SetKonzertmeisterUrl godoc
// @Summary  Save the Konzertmeister iCal URL
// @Tags     users
// @Accept   json
// @Produce  json
// @Param    userId  path  string             true  "User ID"
// @Param    body    body  dto.IcalSyncDto    true  "iCal URL payload"
// @Success  200     {object} dto.IcalSyncDto
// @Failure  400     {object} map[string]string
// @Failure  500     {object} map[string]string
// @Router   /v1/users/{userId}/konzertmeister-url [post]
func (h Schedule) SetKonzertmeisterUrl(c fiber.Ctx) error {
	in, err := body[dto.IcalSyncDto](c)
	if err != nil {
		return err
	}
	if strings.TrimSpace(in.Url) == "" {
		return badRequest(errors.New("Invalid input data"))
	}
	subscription, err := h.Appointments.Subscribe(c.Context(), user(c), in.Url)
	return answer(c, dto.IcalSyncDto{Id: subscription.ID, Url: subscription.URL}, err)
}

// SyncKonzertmeisterUrl godoc
// @Summary  Trigger iCal sync for the configured Konzertmeister URL
// @Tags     users
// @Produce  json
// @Param    userId  path  string  true  "User ID"
// @Success  200     {object} map[string]int
// @Failure  500     {object} map[string]string
// @Router   /v1/users/{userId}/konzertmeister-url/sync [post]
func (h Schedule) SyncKonzertmeisterUrl(c fiber.Ctx) error {
	synced, err := h.Appointments.Sync(c.Context(), user(c))
	return answer(c, fiber.Map{"syncedEvents": synced}, err)
}

// GetCalendarFeed godoc
// @Summary  Public ICS feed of all native club events of the token owner's clubs (from 3 months in the past onward). The token is the authentication.
// @Tags     public
// @Produce  text/calendar
// @Param    token  path  string  true  "Calendar feed token"
// @Success  200  {string} string
// @Failure  404  {object} map[string]string
// @Router   /public/calendar/{token}.ics [get]
func (h Schedule) GetCalendarFeed(c fiber.Ctx) error {
	owner, err := h.FeedOwner(c.Context(), c.Params("token"))
	if err != nil {
		return problem(c, err)
	}
	events, err := h.Events.Feed(c.Context(), owner)
	if err != nil {
		return problem(c, err)
	}
	c.Set(fiber.HeaderContentType, "text/calendar; charset=utf-8")
	return c.SendString(ical.Write(events))
}

// SubstitutePrivacyHeaders keeps the token in the address out of referrers, caches and search engines.
func SubstitutePrivacyHeaders(c fiber.Ctx) error {
	c.Set(fiber.HeaderReferrerPolicy, "no-referrer")
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set("X-Robots-Tag", "noindex, nofollow")
	return c.Next()
}
