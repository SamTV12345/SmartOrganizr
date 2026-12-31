package omr

import (
	"math"
	"slices"
)

// Size of the images the reading network takes.
const (
	stripeW = 1280
	stripeH = 256
)

// stripe is one staff, straightened and scaled for the reading network.
type stripe struct {
	image *gray
	top   float64 // height of the first staff line
	unit  float64
	left  float64 // where the staff begins and ends
	right float64
	begin float64 // where the staff begins on the page
	scale float64 // pixels in the image per pixel along the page
}

// straighten cuts a staff out of the page. Every column is moved and stretched so that
// the staff lines become straight and evenly spaced, however the photo was taken. The
// columns stand at a right angle to the staff, so barlines and stems become upright.
func straighten(page *gray, staves []*staff, i int) *stripe {
	s := staves[i]
	// Four spaces above and below belong to the staff, but not what other staves need.
	above, below := 4.0, 4.0
	for k, other := range staves {
		if k == i {
			continue
		}
		for x := max(s.left, other.left); x < min(s.right, other.right); x += 4 * s.unit {
			top, bottom, unit := s.height(x)
			otherTop, otherBottom := other.at(x)
			if k < i {
				above = min(above, max((top-otherBottom)/unit, 0.5))
			} else {
				below = min(below, max((otherTop-bottom)/unit, 0.5))
			}
		}
	}
	// In a tilted staff the lines are closer together than they are measured upright.
	cos := math.Cos(math.Atan(s.slopeAt(len(s.points)/2, s.right-s.left)))
	base := s.unit * cos
	width := (s.right-s.left)/cos + 4*base
	units := above + 4 + below
	scale := min(stripeW/width, stripeH/(units*base))
	w, h := min(int(width*scale), stripeW), min(int(units*base*scale), stripeH)
	offset := (stripeH - h) / 2

	out := &stripe{
		image: newGray(stripeW, stripeH), top: float64(offset) + above*base*scale, unit: base * scale,
		left: 2 * base * scale, right: (width - 2*base) * scale,
		begin: s.left, scale: scale / cos,
	}
	for k := range out.image.pix {
		out.image.pix[k] = 255
	}
	// Several samples per pixel, so thin lines survive when the page is larger.
	samples := max(int(math.Ceil(1/scale)), 1)
	for x := range w {
		sums := make([]float64, h)
		for sx := range samples {
			along := (float64(x)+(float64(sx)+0.5)/float64(samples))/scale - 2*base
			pageX := s.left + along*cos - 0.5
			top, _, unit := s.height(pageX)
			sin, cos := math.Sincos(math.Atan(s.tilt(pageX)))
			for y := range sums {
				for sy := range samples {
					inUnits := (float64(y)+(float64(sy)+0.5)/float64(samples))/(scale*base) - above
					down := inUnits * unit * cos
					sums[y] += page.at(pageX-down*sin, top+down*cos)
				}
			}
		}
		for y, sum := range sums {
			out.image.pix[(offset+y)*stripeW+x] = uint8(sum/float64(samples*samples) + 0.5)
		}
	}
	return out
}

// across returns where a place on the page is in the image.
func (s *stripe) across(pageX float64) float64 { return s.left + (pageX-s.begin)*s.scale }

// barlines returns the positions of lines from the first to the last staff line. They
// can still lean a little when the photo was taken from the side.
func (s *stripe) barlines() []float64 {
	var result []float64
	start := -1
	for x := range stripeW {
		isLine := s.isBarline(float64(x), 0.8*s.paperAt(x))
		if isLine && start < 0 {
			start = x
		}
		if !isLine && start >= 0 {
			center := float64(start+x-1) / 2
			if n := len(result); n > 0 && center-result[n-1] < 1.5*s.unit {
				result[n-1] = center // double barline
			} else {
				result = append(result, center)
			}
			start = -1
		}
	}
	return slices.DeleteFunc(result, func(x float64) bool { return x < s.left+4*s.unit || x > s.right-2*s.unit })
}

// paperAt is the brightness of the paper around x, which differs with the light.
func (s *stripe) paperAt(x int) float64 {
	var values []float64
	for y := int(s.top); y < int(s.top+4*s.unit); y++ {
		for dx := -3 * int(s.unit); dx <= 3*int(s.unit); dx += 2 {
			if at := x + dx; at >= int(s.left) && at < int(s.right) {
				values = append(values, float64(s.image.pix[y*stripeW+at]))
			}
		}
	}
	if len(values) == 0 {
		return 255
	}
	slices.Sort(values)
	return values[len(values)*3/4]
}

func (s *stripe) isBarline(x, dark float64) bool {
	for lean := -0.2; lean <= 0.2; lean += 0.05 {
		// The share of dark pixels between two heights, in staff spaces.
		covered := func(from, to float64) float64 {
			count, total := 0, 0
			for y := s.top + from*s.unit; y <= s.top+to*s.unit; y++ {
				total++
				if s.image.at(x+lean*(y-s.top-2*s.unit), y) < dark {
					count++
				}
			}
			return float64(count) / float64(max(total, 1))
		}
		// Stems reach past the staff or end inside; barlines do neither.
		if covered(0, 4) > 0.95 && covered(-1.2, -0.4) < 0.5 && covered(4.4, 5.2) < 0.5 {
			return !s.hasNotehead(x, dark)
		}
	}
	return false
}

// hasNotehead tells whether there is a blob as high as a notehead right beside x.
func (s *stripe) hasNotehead(x, dark float64) bool {
	for _, side := range []float64{-0.6, 0.6} {
		run := 0.0
		for y := s.top - 0.6*s.unit; y <= s.top+4.6*s.unit; y++ {
			if s.image.at(x+side*s.unit, y) < dark {
				run++
				continue
			}
			if run > 0.65*s.unit && run < 2*s.unit {
				return true
			}
			run = 0
		}
	}
	return false
}
