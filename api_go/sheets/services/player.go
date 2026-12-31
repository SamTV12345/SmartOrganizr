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
	return keep(ctx, player, key, s.tempos, domain.ErrTempoQuota, tempo)
}

// Views keeps how players want to see their sheets, so that it is the same on every device.
type Views struct{ views domain.ViewRepository }

func NewViews(views domain.ViewRepository) *Views { return &Views{views} }

func (s *Views) Get(ctx context.Context, player kernel.UserID, key domain.Key) (domain.View, bool, error) {
	return s.views.Get(ctx, player, key)
}

func (s *Views) Save(ctx context.Context, player kernel.UserID, key domain.Key, view domain.View) error {
	return keep(ctx, player, key, s.views, domain.ErrViewQuota, view)
}

// settings are one thing a player keeps per sheet.
type settings[T any] interface {
	Get(ctx context.Context, player kernel.UserID, key domain.Key) (T, bool, error)
	Count(ctx context.Context, player kernel.UserID) (int, error)
	Save(ctx context.Context, player kernel.UserID, key domain.Key, value T) error
}

// keep saves a setting unless the player has too many.
func keep[T any](ctx context.Context, player kernel.UserID, key domain.Key, all settings[T], full error, value T) error {
	kept, err := all.Count(ctx, player)
	if err != nil {
		return err
	}
	if !domain.HasRoom(kept, false) {
		_, exists, err := all.Get(ctx, player, key)
		if err != nil {
			return err
		}
		if !exists {
			return full
		}
	}
	return all.Save(ctx, player, key, value)
}
