package omr

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // the formats Recognize accepts
	_ "image/png"
	"math"
)

// gray is a brightness image, 0 is black.
type gray struct {
	w, h int
	pix  []uint8
}

func newGray(w, h int) *gray { return &gray{w: w, h: h, pix: make([]uint8, w*h)} }

const maxPixels = 60_000_000 // a decompressed image must not fill the memory

func decode(file []byte) (*gray, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if config.Width*config.Height > maxPixels || config.Width < 100 || config.Height < 50 {
		return nil, fmt.Errorf("image size %dx%d", config.Width, config.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	bounds := img.Bounds()
	out := newGray(bounds.Dx(), bounds.Dy())
	ycc, isYCC := img.(*image.YCbCr) // photos: brightness is there already
	for y := range out.h {
		row := out.pix[y*out.w:][:out.w]
		if isYCC {
			copy(row, ycc.Y[ycc.YOffset(bounds.Min.X, bounds.Min.Y+y):])
			continue
		}
		for x := range row {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			light := (299*r + 587*g + 114*b) / 1000
			row[x] = uint8((light + 0xffff - a) >> 8) // transparent is white
		}
	}
	return out, nil
}

// crop returns a part of the image; the box is limited to the image.
func (g *gray) crop(x0, y0, x1, y1 int) *gray {
	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, g.w), min(y1, g.h)
	out := newGray(x1-x0, y1-y0)
	for y := range out.h {
		copy(out.pix[y*out.w:][:out.w], g.pix[(y0+y)*g.w+x0:])
	}
	return out
}

// resize scales the image. Every new pixel is the mean of the area it covers, or
// between its neighbours when the image gets larger.
func (g *gray) resize(w, h int) *gray {
	if w == g.w && h == g.h {
		return g
	}
	columns, lines := weights(g.w, w), weights(g.h, h)
	narrow := make([]float32, w*g.h)
	for y := range g.h {
		row := g.pix[y*g.w:][:g.w]
		for x, c := range columns {
			var sum float32
			for i, weight := range c.weights {
				sum += weight * float32(row[c.from+i])
			}
			narrow[y*w+x] = sum
		}
	}
	out := newGray(w, h)
	sums := make([]float32, w)
	for y, l := range lines {
		clear(sums)
		for i, weight := range l.weights {
			for x, v := range narrow[(l.from+i)*w:][:w] {
				sums[x] += weight * v
			}
		}
		for x, v := range sums {
			out.pix[y*w+x] = uint8(v + 0.5)
		}
	}
	return out
}

type part struct {
	from    int
	weights []float32
}

// weights tells for each of the to new pixels which of the from old ones it consists of.
func weights(from, to int) []part {
	scale := float64(from) / float64(to)
	radius := max(scale, 1)
	parts := make([]part, to)
	for i := range parts {
		center := (float64(i)+0.5)*scale - 0.5
		first := max(int(math.Ceil(center-radius)), 0)
		last := min(int(math.Floor(center+radius)), from-1)
		p := part{from: first}
		var sum float32
		for k := first; k <= last; k++ {
			weight := float32(1 - math.Abs(float64(k)-center)/radius)
			p.weights = append(p.weights, weight)
			sum += weight
		}
		if sum == 0 {
			p.from, p.weights, sum = min(max(int(center+0.5), 0), from-1), []float32{1}, 1
		}
		for k := range p.weights {
			p.weights[k] /= sum
		}
		parts[i] = p
	}
	return parts
}

// evenLight evens out shadows (CLAHE: the brightness is spread separately in 8x8
// tiles). The networks were trained on such images, so this follows OpenCV closely.
func (g *gray) evenLight() *gray {
	const tiles = 8
	tileW, tileH := (g.w+tiles-1)/tiles, (g.h+tiles-1)/tiles
	var curves [tiles][tiles][256]float32
	for ty := range tiles {
		for tx := range tiles {
			curves[ty][tx] = g.curve(tx*tileW, ty*tileH, tileW, tileH)
		}
	}
	out := newGray(g.w, g.h)
	for y := range g.h {
		ty0, ty1, fy := between(y, tileH, tiles)
		for x := range g.w {
			tx0, tx1, fx := between(x, tileW, tiles)
			v := g.pix[y*g.w+x]
			top := curves[ty0][tx0][v]*(1-fx) + curves[ty0][tx1][v]*fx
			bottom := curves[ty1][tx0][v]*(1-fx) + curves[ty1][tx1][v]*fx
			out.pix[y*g.w+x] = uint8(top*(1-fy) + bottom*fy + 0.5)
		}
	}
	return out
}

// between returns the two tiles whose centers surround a position, and how close it
// is to the second one.
func between(at, size, tiles int) (first, second int, share float32) {
	t := float64(at)/float64(size) - 0.5
	floor := math.Floor(t)
	return max(int(floor), 0), min(int(floor)+1, tiles-1), float32(t - floor)
}

func (g *gray) curve(x0, y0, w, h int) (curve [256]float32) {
	var histogram [256]int
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			// Tiles can be larger than the image, which continues mirrored there.
			histogram[g.pix[mirror(y, g.h)*g.w+mirror(x, g.w)]]++
		}
	}
	limit := max(w*h/256, 1)
	excess := 0
	for i, n := range histogram {
		if n > limit {
			excess += n - limit
			histogram[i] = limit
		}
	}
	for i := range histogram {
		histogram[i] += excess / 256
	}
	if rest := excess % 256; rest > 0 {
		step := max(256/rest, 1)
		for i := 0; i < 256 && rest > 0; i, rest = i+step, rest-1 {
			histogram[i]++
		}
	}
	sum, scale := 0, 255/float32(w*h)
	for i, n := range histogram {
		sum += n
		curve[i] = min(float32(sum)*scale, 255)
	}
	return curve
}

func mirror(i, size int) int {
	if i >= size {
		i = 2*size - 2 - i
	}
	return max(i, 0)
}

// at returns the brightness between pixels, white outside of the image.
func (g *gray) at(x, y float64) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	pixel := func(x, y int) float64 {
		if x < 0 || y < 0 || x >= g.w || y >= g.h {
			return 255
		}
		return float64(g.pix[y*g.w+x])
	}
	return (pixel(x0, y0)*(1-fx)+pixel(x0+1, y0)*fx)*(1-fy) + (pixel(x0, y0+1)*(1-fx)+pixel(x0+1, y0+1)*fx)*fy
}
