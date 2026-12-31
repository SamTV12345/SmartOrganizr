package domain

import (
	"context"

	"api_go/kernel"
	"api_go/platform/fault"
)

var (
	// ErrNoSheet means that a file is neither a PDF nor a photo we can read.
	ErrNoSheet = fault.New(fault.Unsupported, "only PDF, JPEG and PNG files")
	// ErrBrokenPDF means that a PDF is damaged or protected with a password.
	ErrBrokenPDF = fault.New(fault.Unprocessable, "the PDF cannot be read")
	ErrPageOrder = fault.New(fault.Invalid, "unknown page")
	ErrNoFiles   = fault.New(fault.Invalid, "no files")
)

// Pages are the pages of a piece as one PDF; without pages it is empty.
type Pages struct {
	PDF   []byte
	Count int
}

// Order names the pages to keep, counted from 1, in their new order.
type Order []int

func NewOrder(pages []int, count int) (Order, error) {
	seen := make(map[int]bool, len(pages))
	for _, page := range pages {
		if page < 1 || page > count || seen[page] {
			return nil, ErrPageOrder
		}
		seen[page] = true
	}
	return pages, nil
}

// PageStore keeps the pages of pieces, each together with what was drawn on it.
type PageStore interface {
	// Load returns what is stored for a piece, which may be nothing, or ErrSheetNotFound.
	Load(ctx context.Context, owner kernel.UserID, note kernel.NoteID) ([]byte, error)
	// Change replaces the pages by what change makes of them. Nobody else can change them
	// meanwhile, and after an error everything is as before. If an order is returned the
	// drawings move along with their pages.
	Change(ctx context.Context, owner kernel.UserID, note kernel.NoteID, change func(stored []byte) (Pages, *Order, error)) error
}

// PDFs is what has to be done with files.
type PDFs interface {
	// FromStored makes a PDF of whatever was stored or uploaded, also of a photo.
	FromStored(content []byte) ([]byte, error)
	// Raw returns stored content as it is, without the wrapping of old uploads.
	Raw(content []byte) []byte
	Join(files [][]byte) (Pages, error)
	Count(pdf []byte) (int, error)
	Arrange(pdf []byte, order Order) ([]byte, error)
}
