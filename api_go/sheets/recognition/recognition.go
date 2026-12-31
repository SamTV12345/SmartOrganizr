// Package recognition lets the networks in api_go/omr read photos.
package recognition

import (
	"context"
	"errors"

	"api_go/omr"
	"api_go/omr/nn"
	"api_go/sheets/domain"
)

type noteReader struct{ omr *omr.Recognizer }

// NewNoteReader returns the reader for the networks in a directory, or nil if they are not there.
func NewNoteReader(models string) domain.NoteReader {
	if reader := omr.New(models); reader != nil {
		return noteReader{reader}
	}
	return nil
}

func (r noteReader) Read(ctx context.Context, photos domain.Photos) (domain.MusicXML, error) {
	music, err := r.omr.Recognize(ctx, photos)
	if errors.Is(err, omr.ErrNoStaves) {
		err = domain.ErrNoStaves
	}
	return domain.MusicXML(music), err
}

type textReader struct{ omr *omr.TextReader }

// NewTextReader returns the reader for the networks in a directory, or nil if they are not there.
func NewTextReader(models string) domain.TextReader {
	if reader := omr.NewTextReader(models); reader != nil {
		return textReader{reader}
	}
	return nil
}

func (r textReader) ReadText(ctx context.Context, photo []byte) ([]domain.TextLine, error) {
	lines, err := r.omr.ReadText(ctx, photo)
	if err != nil {
		return nil, err
	}
	result := make([]domain.TextLine, 0, len(lines))
	for _, line := range lines {
		result = append(result, domain.TextLine(line))
	}
	return result, nil
}

// Slow tells that this CPU lacks the instructions that make reading ten times faster.
func Slow() bool { return nn.Slow() }
