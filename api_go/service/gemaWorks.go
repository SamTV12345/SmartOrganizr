package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"database/sql"
	"time"
)

// GemaWorkList returns the saved program as a work list for a GEMA report
// (manager only, like editing the program).
func (s *ClubEventProgramService) GemaWorkList(clubID, userID, eventID string) (dto.GemaWorkListDto, error) {
	if err := s.requireManager(clubID, userID); err != nil {
		return dto.GemaWorkListDto{}, err
	}
	event, err := s.queries.GetClubEventByID(s.ctx, db.GetClubEventByIDParams{ID: eventID, ClubID: clubID})
	if err != nil {
		return dto.GemaWorkListDto{}, err
	}
	club, err := s.queries.FindClubByID(s.ctx, clubID)
	if err != nil {
		return dto.GemaWorkListDto{}, err
	}
	rows, err := s.queries.ListEventProgramWorks(s.ctx, db.ListEventProgramWorksParams{EventID: eventID, ClubID: clubID})
	if err != nil {
		return dto.GemaWorkListDto{}, err
	}
	works := make([]dto.GemaWorkDto, 0, len(rows))
	for i, r := range rows {
		works = append(works, buildGemaWork(i+1, r))
	}
	return dto.GemaWorkListDto{
		ClubName:  club.Club.Name,
		EventName: event.Summary,
		Date:      event.StartDate.Format(time.RFC3339),
		Location:  event.Location.String,
		Works:     works,
	}, nil
}

// buildGemaWork picks composer and arranger from ONE source: the club score if
// it names either of them, otherwise the library note. The two are never mixed,
// since score and note may be different arrangements of the same piece.
func buildGemaWork(position int, r db.ListEventProgramWorksRow) dto.GemaWorkDto {
	work := dto.GemaWorkDto{EntryID: r.ID, Position: position, Title: r.Title, Source: "none", Missing: []string{}}
	pick := func(source string, composer, arranger sql.NullString) bool {
		work.Composer = trimmedOrNil(nullStringPtr(composer))
		work.Arranger = trimmedOrNil(nullStringPtr(arranger))
		if work.Composer == nil && work.Arranger == nil {
			return false
		}
		work.Source = source
		return true
	}
	if !pick("score", r.ScoreComposer, r.ScoreArranger) {
		pick("note", r.NoteComposer, r.NoteArranger)
	}
	if r.DurationMinutes.Valid && r.DurationMinutes.Int32 > 0 {
		work.DurationMinutes = nullInt32Ptr(r.DurationMinutes)
	}
	if work.Composer == nil {
		work.Missing = append(work.Missing, "composer")
	}
	if work.Arranger == nil {
		work.Missing = append(work.Missing, "arranger")
	}
	if work.DurationMinutes == nil {
		work.Missing = append(work.Missing, "duration")
	}
	return work
}
