package service

import (
	"api_go/controllers/dto"
	"api_go/db"
	"context"
	"database/sql"
	"errors"
)

const (
	minTempoBpm          = 30
	maxTempoBpm          = 250
	maxTempoBeatsPerBar  = 12
	maxNoteTempoRowsUser = 20000
)

var (
	ErrNoteTempoKey   = errors.New("invalid pdf key")
	ErrNoteTempoValue = errors.New("bpm must be 30-250 and beatsPerBar 1-12")
	ErrNoteTempoQuota = errors.New("too many saved tempos")
)

// NoteTempoService stores each player's private metronome tempo per PDF.
// Like annotations, rows are scoped to the user, so no access check on the PDF
// itself is needed: nobody can read or change someone else's tempo.
type NoteTempoService struct {
	queries *db.Queries
	ctx     context.Context
}

func NewNoteTempoService(queries *db.Queries) NoteTempoService {
	return NoteTempoService{queries: queries, ctx: context.Background()}
}

func validTempo(bpm, beatsPerBar int) bool {
	return bpm >= minTempoBpm && bpm <= maxTempoBpm && beatsPerBar >= 1 && beatsPerBar <= maxTempoBeatsPerBar
}

// Get returns the saved tempo; Tempo is nil when the caller has none for this PDF.
func (s *NoteTempoService) Get(userID, key string) (dto.NoteTempoDto, error) {
	if !validAnnotationKey(key) {
		return dto.NoteTempoDto{}, ErrNoteTempoKey
	}
	row, err := s.queries.GetNoteTempo(s.ctx, db.GetNoteTempoParams{UserID: userID, PdfKey: key})
	if errors.Is(err, sql.ErrNoRows) {
		return dto.NoteTempoDto{Key: key}, nil
	}
	if err != nil {
		return dto.NoteTempoDto{}, err
	}
	return dto.NoteTempoDto{Key: key, Tempo: &dto.TempoDto{Bpm: int(row.Bpm), BeatsPerBar: int(row.BeatsPerBar)}}, nil
}

func (s *NoteTempoService) Save(userID string, in dto.NoteTempoPutDto) error {
	if !validAnnotationKey(in.Key) {
		return ErrNoteTempoKey
	}
	if !validTempo(in.Bpm, in.BeatsPerBar) {
		return ErrNoteTempoValue
	}
	count, err := s.queries.CountNoteTemposForUser(s.ctx, userID)
	if err != nil {
		return err
	}
	if count >= maxNoteTempoRowsUser {
		// Updating an existing tempo is still fine; only new pieces hit the quota.
		existing, err := s.Get(userID, in.Key)
		if err != nil {
			return err
		}
		if existing.Tempo == nil {
			return ErrNoteTempoQuota
		}
	}
	return s.queries.UpsertNoteTempo(s.ctx, db.UpsertNoteTempoParams{
		UserID: userID, PdfKey: in.Key, Bpm: int32(in.Bpm), BeatsPerBar: int32(in.BeatsPerBar),
	})
}
