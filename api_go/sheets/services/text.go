package services

import (
	"context"
	"time"

	"api_go/platform/fault"
	"api_go/sheets/domain"
)

const textTimeout = time.Minute

var (
	ErrCannotReadText = fault.New(fault.Unavailable, "text recognition is not configured on this server")
	ErrTextNotRead    = fault.New(fault.Unprocessable, "the text could not be read")
)

// Text reads what is printed on photos, on this server and without storing them.
type Text struct {
	reader domain.TextReader // nil: not available on this server
	log    Logger
	// slot allows one photo at a time: reading uses all CPUs anyway.
	slot chan struct{}
}

func NewText(reader domain.TextReader, log Logger) *Text {
	return &Text{reader: reader, log: log, slot: make(chan struct{}, 1)}
}

func (s *Text) Read(ctx context.Context, photo []byte) ([]domain.TextLine, error) {
	if s.reader == nil {
		return nil, ErrCannotReadText
	}
	if !domain.IsPhoto(photo) {
		return nil, domain.ErrNoPhoto
	}
	ctx, cancel := context.WithTimeout(ctx, textTimeout)
	defer cancel()
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return nil, ErrTextNotRead
	}
	lines, err := s.reader.ReadText(ctx, photo)
	if err != nil {
		s.log.Errorf("read text: %v", err)
		return nil, ErrTextNotRead
	}
	return lines, nil
}
