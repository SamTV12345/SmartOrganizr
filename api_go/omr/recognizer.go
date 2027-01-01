// Package omr reads sheet music from photos (optical music recognition) and returns
// it as MusicXML. Everything runs in this process, nothing is sent anywhere.
//
// The neural networks, the meaning of their output and many of the rules come from
// homr (https://github.com/liebharc/homr, AGPL-3.0; weights CC BY-SA 4.0). How it
// works is described in docs/sheet-recognition.md.
package omr

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"

	"api_go/omr/nn"
)

// ErrNoStaves means that there is no sheet music on the pages.
var ErrNoStaves = errors.New("no staves found")

const pageWidth = 1920 // the segmentation network expects pages of about this width

// Recognizer reads sheet music with the networks in a directory.
type Recognizer struct {
	dir  string
	text *TextReader // nil if its networks are not there; then only notes are read
}

// New returns nil if the networks are not there.
func New(dir string) *Recognizer {
	if dir == "" {
		return nil
	}
	for _, name := range []string{"segment", "encoder", "decoder", "numbers"} {
		if _, err := os.Stat(filepath.Join(dir, name+".onnx")); err != nil {
			return nil
		}
	}
	return &Recognizer{dir: dir, text: NewTextReader(dir)}
}

// networks are loaded for each run and freed afterwards: they take a few hundred
// megabytes, but are needed rarely.
type networks struct {
	segment, encoder, decoder, numbers *nn.Model
	text                               *textNetworks
}

func (r *Recognizer) load() (n networks, err error) {
	for name, target := range map[string]**nn.Model{"segment": &n.segment, "encoder": &n.encoder, "decoder": &n.decoder, "numbers": &n.numbers} {
		if *target, err = nn.Load(filepath.Join(r.dir, name+".onnx")); err != nil {
			return n, err
		}
	}
	if r.text != nil {
		text, err := r.text.load()
		if err != nil {
			return n, err
		}
		n.text = &text
	}
	return n, nil
}

// Recognize reads the pages (JPEG or PNG) of one piece.
func (r *Recognizer) Recognize(ctx context.Context, pages [][]byte) (musicXML []byte, err error) {
	defer func() {
		// Strange images must not take the server down.
		if problem := recover(); problem != nil {
			err = fmt.Errorf("recognition: %v", problem)
		}
	}()
	// The networks produce a lot of short-lived data; collecting it early nearly halves
	// the memory needed and costs no measurable time.
	previous := debug.SetGCPercent(20)
	defer func() {
		debug.SetGCPercent(previous)
		go debug.FreeOSMemory()
	}()
	n, err := r.load()
	if err != nil {
		return nil, err
	}
	var all [][][]symbol // per system, per staff in it
	for i, file := range pages {
		image, err := decode(file)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i+1, err)
		}
		systems, err := n.readPage(ctx, image)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i+1, err)
		}
		all = append(all, systems...)
	}
	if len(all) == 0 {
		return nil, ErrNoStaves
	}
	return writeScore(intoParts(all)), nil
}

func (n networks) readPage(ctx context.Context, original *gray) ([][][]symbol, error) {
	page := original.evenLight()
	small, found, err := n.findStaves(ctx, page)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	// A page that fills only a part of the photo is looked at again more closely.
	left, top, right, bottom := bounds(found)
	if right-left < 0.65*float64(small.w) {
		scale := float64(page.w) / float64(small.w)
		margin := 0.05 * (right - left)
		x0, y0 := max(int((left-margin)*scale), 0), max(int((top-margin)*scale), 0)
		closer := original.crop(x0, y0, int((right+margin)*scale), int((bottom+margin)*scale)).evenLight()
		closerSmall, closerFound, err := n.findStaves(ctx, closer)
		if err != nil {
			return nil, err
		}
		if len(closerFound) >= len(found) {
			page, small, found = closer, closerSmall, closerFound
		}
	}

	grouped := systems(found, small)
	scale := float64(page.w) / float64(small.w)
	inPage := make([]*staff, len(found))
	for i, s := range found {
		inPage[i] = s.scaled(scale, 0, 0)
	}
	marks := make([][]mark, len(inPage))
	if n.text != nil {
		if marks, page, err = n.text.readMarks(ctx, page, inPage); err != nil {
			return nil, err
		}
	}
	read, err := n.readStaves(ctx, page, inPage, marks)
	if err != nil {
		return nil, err
	}
	var result [][][]symbol
	for _, system := range grouped {
		result = append(result, read[:len(system)])
		read = read[len(system):]
	}
	return result, nil
}

// readStaves reads several staves at once: reading goes note by note, so a single
// staff cannot make use of all CPUs.
func (n networks) readStaves(ctx context.Context, page *gray, staves []*staff, marks [][]mark) ([][]symbol, error) {
	result, problems := make([][]symbol, len(staves)), make([]error, len(staves))
	places := make(chan struct{}, min(runtime.GOMAXPROCS(0), 4))
	var wg sync.WaitGroup
	for i := range staves {
		wg.Go(func() {
			places <- struct{}{}
			defer func() {
				if problem := recover(); problem != nil {
					problems[i] = fmt.Errorf("staff %d: %v", i+1, problem)
				}
				<-places
			}()
			stripe := straighten(page, staves, i)
			if result[i], problems[i] = n.read(ctx, stripe); problems[i] == nil {
				result[i], problems[i] = n.readNumbers(stripe, result[i])
				result[i] = stripe.withMarks(result[i], marks[i])
				stripe.correctFermatas(result[i])
			}
		})
	}
	wg.Wait()
	return result, errors.Join(problems...)
}

func bounds(staves []*staff) (left, top, right, bottom float64) {
	left, top = math.Inf(1), math.Inf(1)
	for _, s := range staves {
		left, right = min(left, s.left), max(right, s.right)
		for _, p := range s.points {
			top, bottom = min(top, p.top-5*s.unit), max(bottom, p.bottom+5*s.unit)
		}
	}
	return left, top, right, bottom
}

// findStaves lets the segmentation network look at the page, tile by tile.
func (n networks) findStaves(ctx context.Context, page *gray) (*classes, []*staff, error) {
	const tile, count = 320, 6
	small := page.resize(pageWidth, max(page.h*pageWidth/page.w, tile))
	result := &classes{w: small.w, h: small.h, of: make([]uint8, small.w*small.h)}
	for y := 0; y < small.h; y += tile {
		for x := 0; x < small.w; x += tile {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			part := small.crop(min(x, small.w-tile), min(y, small.h-tile), min(x, small.w-tile)+tile, min(y, small.h-tile)+tile)
			if part.isBlank() {
				continue
			}
			input := make([]float32, 3*tile*tile)
			for i, v := range part.pix {
				input[i], input[tile*tile+i], input[2*tile*tile+i] = float32(v), float32(v), float32(v)
			}
			out, err := n.segment.Run(map[string]*nn.Tensor{"input": nn.New(input, 1, 3, tile, tile)})
			if err != nil {
				return nil, nil, err
			}
			scores := out["output"].F
			for i := range part.pix {
				best := 0
				for class := 1; class < count; class++ {
					if scores[class*tile*tile+i] > scores[best*tile*tile+i] {
						best = class
					}
				}
				result.of[(min(y, small.h-tile)+i/tile)*small.w+min(x, small.w-tile)+i%tile] = uint8(best)
			}
		}
	}
	return result, findStaves(result), nil
}

// isBlank tells whether an image shows nothing but paper or table.
func (g *gray) isBlank() bool {
	var sum, squares float64
	for _, v := range g.pix {
		sum += float64(v)
		squares += float64(v) * float64(v)
	}
	mean := sum / float64(len(g.pix))
	return squares/float64(len(g.pix))-mean*mean < 16
}
