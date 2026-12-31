// Package pdf makes and rearranges PDFs with pdfcpu.
package pdf

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"image"
	_ "image/jpeg" // photos
	_ "image/png"  // photos
	"io"
	"strconv"

	"api_go/sheets/domain"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func init() {
	// Keep pdfcpu from writing a config dir under os.UserConfigDir on first use.
	api.DisableConfigDir()
}

type Tool struct{}

var _ domain.PDFs = Tool{}

// Raw returns stored content as it is. Older uploads were stored as a data URL
// ("data:application/pdf;base64,...").
func (Tool) Raw(content []byte) []byte {
	if i := bytes.IndexByte(content, ','); i >= 0 && bytes.HasPrefix(content, []byte("data:")) {
		if decoded, err := base64.StdEncoding.DecodeString(string(content[i+1:])); err == nil {
			return decoded
		}
	}
	return content
}

// FromStored makes a PDF of what was uploaded or stored. Until 2026 the photo taken while
// creating a piece was stored as it is; such pieces work again this way.
func (t Tool) FromStored(content []byte) ([]byte, error) {
	content = t.Raw(content)
	if bytes.HasPrefix(content, []byte("%PDF")) {
		return content, nil
	}
	return fromPhoto(content)
}

func fromPhoto(photo []byte) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(photo))
	if err != nil {
		return nil, domain.ErrNoSheet
	}
	page := pdfcpu.DefaultImportConfig()
	page.Pos, page.Scale = types.Center, 1
	if config.Width > config.Height {
		page.PageSize, page.PageDim = "A4L", &types.Dim{Width: page.PageDim.Height, Height: page.PageDim.Width}
	}
	var out bytes.Buffer
	if err := api.ImportImages(context.Background(), nil, &out, []io.Reader{bytes.NewReader(photo)}, page, nil); err != nil {
		return nil, domain.ErrNoSheet
	}
	turn := photoRotation(photo)
	if turn == 0 {
		return out.Bytes(), nil
	}
	var turned bytes.Buffer
	if err := api.Rotate(context.Background(), bytes.NewReader(out.Bytes()), &turned, turn, nil, nil); err != nil {
		return nil, err
	}
	return turned.Bytes(), nil
}

// Join makes one PDF of several PDFs and photos, in order.
func (t Tool) Join(files [][]byte) (domain.Pages, error) {
	pdfs, count := make([][]byte, 0, len(files)), 0
	for _, file := range files {
		pdf, err := t.FromStored(file)
		if err != nil {
			return domain.Pages{}, err
		}
		pages, err := t.Count(pdf)
		if err != nil {
			return domain.Pages{}, err
		}
		pdfs = append(pdfs, pdf)
		count += pages
	}
	pdf, err := Merge(pdfs)
	return domain.Pages{PDF: pdf, Count: count}, err
}

// Merge puts PDFs behind each other.
func Merge(pdfs [][]byte) ([]byte, error) {
	if len(pdfs) == 1 {
		return pdfs[0], nil
	}
	readers := make([]io.ReadSeeker, 0, len(pdfs))
	for _, pdf := range pdfs {
		readers = append(readers, bytes.NewReader(pdf))
	}
	var out bytes.Buffer
	if err := api.MergeRaw(context.Background(), readers, &out, false, nil); err != nil {
		return nil, domain.ErrBrokenPDF
	}
	return out.Bytes(), nil
}

func (Tool) Count(pdf []byte) (int, error) {
	count, err := api.PageCount(context.Background(), bytes.NewReader(pdf), nil)
	if err != nil || count == 0 {
		return 0, domain.ErrBrokenPDF
	}
	return count, nil
}

func (Tool) Arrange(pdf []byte, order domain.Order) ([]byte, error) {
	pages := make([]string, 0, len(order))
	for _, page := range order {
		pages = append(pages, strconv.Itoa(page))
	}
	var out bytes.Buffer
	if err := api.Collect(context.Background(), bytes.NewReader(pdf), &out, pages, nil); err != nil {
		return nil, domain.ErrBrokenPDF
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
