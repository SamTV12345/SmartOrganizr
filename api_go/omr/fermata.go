package omr

import (
	"math"
	"slices"
	"strings"
)

// correctFermatas looks at the ink above and below the staff. The reading network takes a
// fermata for a trill if there were trills before it or blurred ink around it.
func (s *stripe) correctFermatas(symbols []symbol) {
	const line = 0.3 // spaces around the outer staff lines
	above, below := int(s.top-line*s.unit), int(s.top+(4+line)*s.unit)
	room := int(3.5 * s.unit)
	fermatas := append(s.fermatasIn(above-room, above, false), s.fermatasIn(below, below+room, true)...)
	for _, x := range fermatas {
		i := s.noteAt(symbols, x, 3.5)
		if i < 0 || !strings.Contains(symbols[i].articulation, "trill") {
			continue
		}
		signs := slices.DeleteFunc(strings.Split(symbols[i].articulation, "_"), func(sign string) bool { return sign == "trill" || sign == "fermata" })
		symbols[i].articulation = strings.Join(append(signs, "fermata"), "_")
	}
}

// fermatasIn returns where between two heights there are small bows with a dot in them.
// Below a staff they are upside down.
func (s *stripe) fermatasIn(top, bottom int, upsideDown bool) []float64 {
	top, bottom = max(top, 0), min(bottom, s.image.h)
	if bottom-top < 2 {
		return nil
	}
	area := s.image.crop(0, top, s.image.w, bottom)
	if upsideDown {
		for y := range area.h / 2 {
			other := area.h - 1 - y
			for x := range area.w {
				a, b := y*area.w+x, other*area.w+x
				area.pix[a], area.pix[b] = area.pix[b], area.pix[a]
			}
		}
	}
	dark := area.dark(darkLine, s.unit)
	seen := make([]bool, len(dark))
	var shapes [][]spotPoint
	for start, ink := range dark {
		if seen[start] || ink == 0 {
			continue
		}
		var shape []spotPoint
		for _, at := range spread(dark, seen, area.w, start) {
			shape = append(shape, spotPoint{float64(at % area.w), float64(at / area.w)})
		}
		shapes = append(shapes, shape)
	}
	var found []float64
	for _, bow := range shapes {
		if isBow(bow, s.unit) && slices.ContainsFunc(shapes, func(dot []spotPoint) bool {
			return isDotIn(boundsOf(dot), boundsOf(bow), s.unit)
		}) {
			b := boundsOf(bow)
			found = append(found, (b.left+b.right)/2)
		}
	}
	return found
}

// isBow tells whether ink is highest in its middle, comes down on both sides and is open
// below.
func isBow(ink []spotPoint, unit float64) bool {
	b := boundsOf(ink)
	w, h := b.right-b.left, b.bottom-b.top
	if w < 1.5*unit || w > 3.5*unit || h < 0.6*unit || h > 2*unit {
		return false
	}
	// Any ink in a part of the box, with its corners from 0 to 1.
	anyIn := func(left, top, right, bottom float64) bool {
		return slices.ContainsFunc(ink, func(p spotPoint) bool {
			x, y := (p.x-b.left)/w, (p.y-b.top)/h
			return x >= left && x <= right && y >= top && y <= bottom
		})
	}
	ends := anyIn(0, 0.7, 0.2, 1) && anyIn(0.8, 0.7, 1, 1)
	return ends && !anyIn(0, 0, 0.1, 0.2) && !anyIn(0.9, 0, 1, 0.2) && !anyIn(0.35, 0.6, 0.65, 1)
}

func isDotIn(dot, bow spotBounds, unit float64) bool {
	w, h := dot.right-dot.left, dot.bottom-dot.top
	x, y := (dot.left+dot.right)/2, (dot.top+dot.bottom)/2
	return w < 0.9*unit && h < 0.9*unit && math.Abs(x-(bow.left+bow.right)/2) < 0.4*unit && y > (bow.top+bow.bottom)/2 && y < bow.bottom+0.3*unit
}
