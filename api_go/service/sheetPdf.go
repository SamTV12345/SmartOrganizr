package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	_ "image/jpeg" // photos
	_ "image/png"  // photos
	"io"
	"strconv"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	// ErrNoSheet means that a file is neither a PDF nor a photo we can read.
	ErrNoSheet = errors.New("only PDF, JPEG and PNG files")
	// ErrBrokenPDF means that a PDF is damaged or protected with a password.
	ErrBrokenPDF = errors.New("the PDF cannot be read")
	// ErrPageOrder means that an order names pages that do not exist.
	ErrPageOrder = errors.New("unknown page")
)

func isPDF(content []byte) bool { return bytes.HasPrefix(content, []byte("%PDF")) }

// sheetPDF makes a PDF of what was uploaded or stored for a piece. Until 2026 the photo
// taken while creating a piece was stored as it is; such pieces work again this way.
func sheetPDF(content []byte) ([]byte, error) {
	content = decodeStoredPDF(content)
	if isPDF(content) {
		return content, nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, ErrNoSheet
	}
	turn := photoRotation(content)
	page := pdfcpu.DefaultImportConfig()
	page.Pos, page.Scale = types.Center, 1
	if config.Width > config.Height {
		page.PageSize, page.PageDim = "A4L", &types.Dim{Width: page.PageDim.Height, Height: page.PageDim.Width}
	}
	var out bytes.Buffer
	if err := api.ImportImages(context.Background(), nil, &out, []io.Reader{bytes.NewReader(content)}, page, nil); err != nil {
		return nil, ErrNoSheet
	}
	if turn == 0 {
		return out.Bytes(), nil
	}
	var turned bytes.Buffer
	if err := api.Rotate(context.Background(), bytes.NewReader(out.Bytes()), &turned, turn, nil, nil); err != nil {
		return nil, err
	}
	return turned.Bytes(), nil
}

// joinSheets makes one PDF of several PDFs and photos, in order.
func joinSheets(sheets [][]byte) ([]byte, error) {
	pdfs := make([]io.ReadSeeker, 0, len(sheets))
	var only []byte
	for _, sheet := range sheets {
		pdf, err := sheetPDF(sheet)
		if err != nil {
			return nil, err
		}
		if count, err := pageCount(pdf); err != nil || count == 0 {
			return nil, ErrBrokenPDF
		}
		only = pdf
		pdfs = append(pdfs, bytes.NewReader(pdf))
	}
	if len(pdfs) == 1 {
		return only, nil
	}
	var out bytes.Buffer
	if err := api.MergeRaw(context.Background(), pdfs, &out, false, nil); err != nil {
		return nil, ErrBrokenPDF
	}
	return out.Bytes(), nil
}

func pageCount(pdf []byte) (int, error) {
	return api.PageCount(context.Background(), bytes.NewReader(pdf), nil)
}

// orderPages keeps the given pages (from 1) in the given order.
func orderPages(pdf []byte, order []int) ([]byte, error) {
	count, err := pageCount(pdf)
	if err != nil {
		return nil, ErrBrokenPDF
	}
	seen := make(map[int]bool, len(order))
	pages := make([]string, 0, len(order))
	for _, page := range order {
		if page < 1 || page > count || seen[page] {
			return nil, ErrPageOrder
		}
		seen[page] = true
		pages = append(pages, strconv.Itoa(page))
	}
	var out bytes.Buffer
	if err := api.Collect(context.Background(), bytes.NewReader(pdf), &out, pages, nil); err != nil {
		return nil, ErrBrokenPDF
	}
	return out.Bytes(), nil
}

const (
	jpegStart     = 0xFFD8
	jpegExif      = 0xFFE1
	jpegImageData = 0xFFDA
	exifRotation  = 0x0112
)

// photoRotation tells how far a photo has to be turned clockwise. Phones only note this in
// the file; the browser applies it before it sends a photo, but older ones were stored raw.
func photoRotation(jpeg []byte) int {
	if len(jpeg) < 4 || binary.BigEndian.Uint16(jpeg) != jpegStart {
		return 0
	}
	for at := 2; at+4 <= len(jpeg); {
		marker, size := binary.BigEndian.Uint16(jpeg[at:]), int(binary.BigEndian.Uint16(jpeg[at+2:]))
		end := at + 2 + size
		if marker == jpegImageData || marker < 0xFF00 || size < 2 || end > len(jpeg) {
			return 0
		}
		if exif, ok := bytes.CutPrefix(jpeg[at+4:end], []byte("Exif\x00\x00")); ok && marker == jpegExif {
			return exifTurn(exif)
		}
		at = end
	}
	return 0
}

func exifTurn(exif []byte) int {
	if len(exif) < 8 {
		return 0
	}
	var order binary.ByteOrder = binary.BigEndian
	if exif[0] == 'I' {
		order = binary.LittleEndian
	}
	start := int(order.Uint32(exif[4:]))
	if start < 8 || start+2 > len(exif) {
		return 0
	}
	entries := int(order.Uint16(exif[start:]))
	for i := range entries {
		at := start + 2 + 12*i
		if at+12 > len(exif) {
			return 0
		}
		if order.Uint16(exif[at:]) == exifRotation {
			return map[uint16]int{3: 180, 6: 90, 8: 270}[order.Uint16(exif[at+8:])]
		}
	}
	return 0
}
