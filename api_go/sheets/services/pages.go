package services

import (
	"context"

	"api_go/kernel"
	"api_go/sheets/domain"
)

// Pages manages the pages of the pieces in people's own libraries.
type Pages struct {
	store domain.PageStore
	pdfs  domain.PDFs
}

func NewPages(store domain.PageStore, pdfs domain.PDFs) *Pages {
	return &Pages{store: store, pdfs: pdfs}
}

// PDF returns the pages as a PDF, whatever was stored. It is empty without pages.
func (s *Pages) PDF(ctx context.Context, user kernel.UserID, note kernel.NoteID) ([]byte, error) {
	stored, err := s.store.Load(ctx, user, note)
	if err != nil || len(stored) == 0 {
		return nil, err
	}
	if pdf, err := s.pdfs.FromStored(stored); err == nil {
		return pdf, nil
	}
	// Better something the user can download than nothing.
	return s.pdfs.Raw(stored), nil
}

// Add puts photos and PDFs behind the present pages.
func (s *Pages) Add(ctx context.Context, user kernel.UserID, note kernel.NoteID, files [][]byte) error {
	return s.join(ctx, user, note, files, true)
}

// Replace puts photos and PDFs in the place of the present pages.
func (s *Pages) Replace(ctx context.Context, user kernel.UserID, note kernel.NoteID, files [][]byte) error {
	return s.join(ctx, user, note, files, false)
}

// AddFirst puts photos into a piece that has no pages yet and leaves any other alone.
func (s *Pages) AddFirst(ctx context.Context, user kernel.UserID, note kernel.NoteID, files [][]byte) error {
	stored, err := s.store.Load(ctx, user, note)
	if err != nil || len(stored) > 0 {
		return err
	}
	return s.Add(ctx, user, note, files)
}

func (s *Pages) join(ctx context.Context, user kernel.UserID, note kernel.NoteID, files [][]byte, keep bool) error {
	if len(files) == 0 {
		return domain.ErrNoFiles
	}
	return s.store.Change(ctx, user, note, func(stored []byte) (domain.Pages, *domain.Order, error) {
		all := files
		if keep && len(stored) > 0 {
			all = append([][]byte{stored}, files...)
		}
		pages, err := s.pdfs.Join(all)
		return pages, nil, err
	})
}

// Arrange keeps the given pages in the given order; without any the PDF is removed.
func (s *Pages) Arrange(ctx context.Context, user kernel.UserID, note kernel.NoteID, wanted []int) error {
	return s.store.Change(ctx, user, note, func(stored []byte) (domain.Pages, *domain.Order, error) {
		if len(wanted) == 0 {
			return domain.Pages{}, &domain.Order{}, nil
		}
		pdf, err := s.pdfs.FromStored(stored)
		if err != nil {
			return domain.Pages{}, nil, err
		}
		count, err := s.pdfs.Count(pdf)
		if err != nil {
			return domain.Pages{}, nil, err
		}
		order, err := domain.NewOrder(wanted, count)
		if err != nil {
			return domain.Pages{}, nil, err
		}
		pdf, err = s.pdfs.Arrange(pdf, order)
		return domain.Pages{PDF: pdf, Count: len(order)}, &order, err
	})
}
