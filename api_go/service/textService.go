package service

import (
	"api_go/controllers/dto"
	"api_go/omr"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3/log"
)

const textTimeout = time.Minute

var (
	ErrTextUnavailable = errors.New("text recognition is not configured on this server")
	ErrTextFileType    = errors.New("only JPEG and PNG files can be read")
	ErrTextFailed      = errors.New("the text could not be read")
)

// PhotoReader reads the printed text on a photo.
type PhotoReader interface {
	ReadText(ctx context.Context, file []byte) ([]omr.TextLine, error)
}

// NewPhotoReader returns the reader for the networks in a directory, or nil if they
// are not there. Tests replace it.
var NewPhotoReader = func(models string) PhotoReader {
	if reader := omr.NewTextReader(models); reader != nil {
		return reader
	}
	return nil
}

// TextService reads text from photos, on this server and without storing them.
type TextService struct {
	reader PhotoReader // nil: not available on this server
	// slot allows one photo at a time: reading uses all CPUs anyway.
	slot chan struct{}
}

func NewTextService(reader PhotoReader) *TextService {
	return &TextService{reader: reader, slot: make(chan struct{}, 1)}
}

func (s *TextService) Read(file []byte) (dto.TextDto, error) {
	out := dto.TextDto{Lines: []dto.TextLineDto{}}
	if s.reader == nil {
		return out, ErrTextUnavailable
	}
	if kind := http.DetectContentType(file); kind != "image/jpeg" && kind != "image/png" {
		return out, ErrTextFileType
	}
	ctx, cancel := context.WithTimeout(context.Background(), textTimeout)
	defer cancel()
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return out, ErrTextFailed
	}
	lines, err := s.reader.ReadText(ctx, file)
	if err != nil {
		log.Errorf("read text: %v", err)
		return out, ErrTextFailed
	}
	for _, line := range lines {
		out.Lines = append(out.Lines, dto.TextLineDto(line))
	}
	return out, nil
}
