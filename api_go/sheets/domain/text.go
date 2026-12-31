package domain

import "context"

// TextLine is a line of printed text. Places and sizes are parts of the photo's width and height.
type TextLine struct {
	Text                string
	Confidence          float64
	X, Y, Width, Height float64
}

// TextReader reads the printed text on a photo, from top to bottom.
type TextReader interface {
	ReadText(ctx context.Context, photo []byte) ([]TextLine, error)
}
