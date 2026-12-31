package omr

import (
	"math"
	"slices"
)

type spotPoint struct{ x, y float64 }

// textBox is a box around text that may be tilted.
type textBox struct {
	x, y  float64 // center
	w, h  float64 // along and across the text
	angle float64 // of the text, 0 is level
}

func (b textBox) left() float64  { return b.x - b.w/2 }
func (b textBox) right() float64 { return b.x + b.w/2 }

// grown widens the box: the network marks only the core of the text.
func (b textBox) grown() textBox {
	margin := 1.5 * b.w * b.h / (2 * (b.w + b.h))
	b.w, b.h = b.w+2*margin, b.h+2*margin
	return b
}

func (b textBox) scaled(x, y float64) textBox {
	return textBox{x: b.x * x, y: b.y * y, w: b.w * x, h: b.h * y, angle: b.angle}
}

// isBefore tells whether the other box continues the text of this one.
func (b textBox) isBefore(next textBox) bool {
	gap := next.left() - b.right()
	small, large := min(b.h, next.h), max(b.h, next.h)
	// Where this box would be at the start of the next one.
	level := b.y + math.Tan(b.angle)*(next.left()-b.x)
	nextLevel := next.y - math.Tan(next.angle)*next.w/2
	return gap > -0.6*small && gap < 0.6*small && small > 0.65*large && math.Abs(level-nextLevel) < 0.3*small
}

func (b textBox) corners() []spotPoint {
	cos, sin := math.Cos(b.angle), math.Sin(b.angle)
	var corners []spotPoint
	for _, side := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		along, across := side[0]*b.w/2, side[1]*b.h/2
		corners = append(corners, spotPoint{b.x + along*cos - across*sin, b.y + along*sin + across*cos})
	}
	return corners
}

// joinBoxes puts words that stand side by side in the same size into one box. The boxes
// come back from top to bottom.
func joinBoxes(words []textBox) []textBox {
	slices.SortFunc(words, func(a, b textBox) int { return compare(a.left(), b.left()) })
	var lines []textBox
	for _, word := range words {
		i := slices.IndexFunc(lines, func(line textBox) bool { return line.isBefore(word) })
		if i < 0 {
			lines = append(lines, word)
			continue
		}
		if both, ok := boxAround(hull(append(lines[i].corners(), word.corners()...))); ok {
			lines[i] = both
		}
	}
	slices.SortStableFunc(lines, func(a, b textBox) int { return compare(a.y, b.y) })
	return lines
}

func compare(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// cutOut returns what is in the box, level and as many pixels high.
func (b textBox) cutOut(page *gray, height int) *gray {
	out := newGray(min(max(int(b.w/b.h*float64(height)), height), maxLineWidth), height)
	stepX, stepY := b.w/float64(out.w), b.h/float64(height)
	cos, sin := math.Cos(b.angle), math.Sin(b.angle)
	// Large letters shrink; then several points per pixel are looked at.
	samples := max(int(math.Ceil(stepY/1.5)), 1)
	for i := range out.pix {
		var sum float64
		for s := range samples * samples {
			along := (float64(i%out.w)+(float64(s%samples)+0.5)/float64(samples))*stepX - b.w/2
			across := (float64(i/out.w)+(float64(s/samples)+0.5)/float64(samples))*stepY - b.h/2
			sum += page.at(b.x+along*cos-across*sin-0.5, b.y+along*sin+across*cos-0.5)
		}
		out.pix[i] = uint8(sum/float64(samples*samples) + 0.5)
	}
	return out
}

// place returns the point of the page at a part of the width and height of the box.
func (b textBox) place(along, across float64) (x, y float64) {
	along, across = (along-0.5)*b.w, (across-0.5)*b.h
	cos, sin := math.Cos(b.angle), math.Sin(b.angle)
	return b.x + along*cos - across*sin, b.y + along*sin + across*cos
}

// holds tells whether a point of the page is in the box.
func (b textBox) holds(x, y float64) bool {
	along, across := b.within(x, y)
	return math.Abs(along) <= b.w/2 && math.Abs(across) <= b.h/2
}

// within returns where a point of the page is along and across the box, from its middle.
func (b textBox) within(x, y float64) (along, across float64) {
	cos, sin := math.Cos(b.angle), math.Sin(b.angle)
	return (x-b.x)*cos + (y-b.y)*sin, (y-b.y)*cos - (x-b.x)*sin
}

// spot is an area the network takes for text.
type spot struct {
	outline   []spotPoint // corners of the hull around it
	certainty float64
}

// spots returns connected areas of likely text.
func spots(chances []float32, width int) []spot {
	seen := make([]bool, len(chances))
	var result []spot
	for start, chance := range chances {
		if seen[start] || chance <= textChance {
			continue
		}
		area := spread(chances, seen, width, start)
		points := make([]spotPoint, len(area))
		var sum float64
		for i, at := range area {
			points[i] = spotPoint{float64(at%width) + 0.5, float64(at/width) + 0.5}
			sum += float64(chances[at])
		}
		result = append(result, spot{hull(points), sum / float64(len(area))})
	}
	return result
}

// spread returns the points of likely text connected with the start and marks them as seen.
func spread(chances []float32, seen []bool, width, start int) []int {
	seen[start] = true
	area := []int{start}
	for i := 0; i < len(area); i++ {
		x, y := area[i]%width, area[i]/width
		for nextY := max(y-1, 0); nextY <= min(y+1, len(chances)/width-1); nextY++ {
			for nextX := max(x-1, 0); nextX <= min(x+1, width-1); nextX++ {
				if next := nextY*width + nextX; !seen[next] && chances[next] > textChance {
					seen[next] = true
					area = append(area, next)
				}
			}
		}
	}
	return area
}

// hull returns the corners of the smallest area without dents around the points.
func hull(points []spotPoint) []spotPoint {
	slices.SortFunc(points, func(a, b spotPoint) int {
		if a.x != b.x {
			return compare(a.x, b.x)
		}
		return compare(a.y, b.y)
	})
	half := func(points []spotPoint) []spotPoint {
		var corners []spotPoint
		for _, p := range points {
			for len(corners) > 1 {
				a, b := corners[len(corners)-2], corners[len(corners)-1]
				if (b.x-a.x)*(p.y-a.y)-(b.y-a.y)*(p.x-a.x) > 0 {
					break
				}
				corners = corners[:len(corners)-1]
			}
			corners = append(corners, p)
		}
		return corners[:len(corners)-1]
	}
	if len(points) < 3 {
		return points
	}
	lower := half(points)
	slices.Reverse(points)
	return append(lower, half(points)...)
}

const minTextHeight = 3 // pixels in the searched image; less is dust

// boxAround returns the smallest box around a hull. One side of it lies on the hull.
func boxAround(corners []spotPoint) (textBox, bool) {
	best, smallest := textBox{}, math.Inf(1)
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		// Text runs from left to right, so only tilts up to 45 degrees count.
		angle := math.Atan2(b.y-a.y, b.x-a.x)
		angle -= math.Round(angle/(math.Pi/2)) * math.Pi / 2
		cos, sin := math.Cos(angle), math.Sin(angle)
		left, right, top, bottom := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range corners {
			along, across := p.x*cos+p.y*sin, p.y*cos-p.x*sin
			left, right = min(left, along), max(right, along)
			top, bottom = min(top, across), max(bottom, across)
		}
		w, h := right-left+1, bottom-top+1
		if w*h < smallest {
			along, across := (left+right)/2, (top+bottom)/2
			smallest, best = w*h, textBox{x: along*cos - across*sin, y: along*sin + across*cos, w: w, h: h, angle: angle}
		}
	}
	return best, len(corners) > 2 && best.h >= minTextHeight && best.w >= minTextHeight
}
