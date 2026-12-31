package services

import (
	"context"

	"api_go/kernel"
	"api_go/sheets/domain"
)

// Drawings keeps what players draw and write on their sheet music.
type Drawings struct{ drawings domain.DrawingRepository }

func NewDrawings(drawings domain.DrawingRepository) *Drawings { return &Drawings{drawings} }

func (s *Drawings) List(ctx context.Context, player kernel.UserID, key domain.Key) ([]domain.Drawing, error) {
	return s.drawings.List(ctx, player, key)
}

// Save replaces what is on one page; an empty page is forgotten.
func (s *Drawings) Save(ctx context.Context, player kernel.UserID, key domain.Key, drawing domain.Drawing) error {
	if drawing.IsEmpty() {
		return s.drawings.Remove(ctx, player, key, drawing.Page)
	}
	kept, err := s.drawings.Count(ctx, player)
	if err != nil {
		return err
	}
	if !domain.HasRoom(kept, false) {
		exists, err := s.exists(ctx, player, key, drawing.Page)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ErrDrawingQuota
		}
	}
	return s.drawings.Save(ctx, player, key, drawing)
}

func (s *Drawings) exists(ctx context.Context, player kernel.UserID, key domain.Key, page int) (bool, error) {
	present, err := s.drawings.List(ctx, player, key)
	if err != nil {
		return false, err
	}
	for _, drawing := range present {
		if drawing.Page == page {
			return true, nil
		}
	}
	return false, nil
}

// Tempos keeps the metronome setting of players for each PDF.
type Tempos struct{ tempos domain.TempoRepository }

func NewTempos(tempos domain.TempoRepository) *Tempos { return &Tempos{tempos} }

func (s *Tempos) Get(ctx context.Context, player kernel.UserID, key domain.Key) (domain.Tempo, bool, error) {
	return s.tempos.Get(ctx, player, key)
}

func (s *Tempos) Save(ctx context.Context, player kernel.UserID, key domain.Key, tempo domain.Tempo) error {
	kept, err := s.tempos.Count(ctx, player)
	if err != nil {
		return err
	}
	if !domain.HasRoom(kept, false) {
		_, exists, err := s.tempos.Get(ctx, player, key)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ErrTempoQuota
		}
	}
	return s.tempos.Save(ctx, player, key, tempo)
}
