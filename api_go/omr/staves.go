package omr

import (
	"cmp"
	"math"
	"slices"
)

// What the segmentation network tells about a pixel.
const (
	classStem  = 1 // stems, rests and barlines
	classStaff = 4
)

// classes is the result of the segmentation: one class per pixel.
type classes struct {
	w, h int
	of   []uint8
}

// A staff is found by looking at narrow vertical strips of the page: wherever five
// staff lines lie below each other at even distances, a staff passes through. The
// finds of neighbouring strips are joined, which follows any tilt or bend.
type staff struct {
	points []crossing // from left to right
	unit   float64    // distance of two lines
	left   float64    // the staff reaches from here
	right  float64    // to here
}

// crossing is where the staff passes a strip.
type crossing struct{ x, top, bottom float64 }

const stripWidth = 8

func findStaves(c *classes) []*staff {
	strips := make([][]line, c.w/stripWidth)
	var gaps []float64
	for i := range strips {
		strips[i] = c.lines(i * stripWidth)
		for k := 1; k < len(strips[i]); k++ {
			gaps = append(gaps, strips[i][k].y-strips[i][k-1].y)
		}
	}
	unit := commonGap(gaps)
	if unit == 0 {
		return nil
	}
	var staves []*staff
	for i, lines := range strips {
		x := (float64(i) + 0.5) * stripWidth
		for _, found := range fives(lines, unit) {
			found.x = x
			if s := continues(staves, found, unit); s != nil {
				s.points = append(s.points, found)
			} else {
				staves = append(staves, &staff{points: []crossing{found}})
			}
		}
	}
	staves = joinPieces(staves, unit)
	staves = slices.DeleteFunc(staves, func(s *staff) bool {
		last := len(s.points) - 1
		return s.points[last].x-s.points[0].x < 12*unit || float64(last+1)*stripWidth < 5*unit
	})
	for _, s := range staves {
		s.finish(c)
	}
	staves = withoutDoubles(staves)
	slices.SortFunc(staves, func(a, b *staff) int { return int(a.center() - b.center()) })
	return staves
}

// withoutDoubles removes staves that lie on others: ledger lines can look like a
// staff that starts one line higher.
func withoutDoubles(staves []*staff) []*staff {
	slices.SortFunc(staves, func(a, b *staff) int { return cmp.Compare(len(b.points), len(a.points)) })
	var result []*staff
	for _, s := range staves {
		middle := s.points[len(s.points)/2]
		if !slices.ContainsFunc(result, func(o *staff) bool {
			top, bottom := o.at(middle.x)
			return middle.x > o.left && middle.x < o.right && middle.top < bottom+o.unit/2 && middle.bottom > top-o.unit/2
		}) {
			result = append(result, s)
		}
	}
	return result
}

type line struct{ y, weight float64 }

// lines returns the heights at which staff lines pass the strip starting at x.
func (c *classes) lines(x int) []line {
	var result []line
	var sum, weight float64
	for y := range c.h {
		count := 0
		for _, class := range c.of[y*c.w+x:][:stripWidth] {
			if class == classStaff {
				count++
			}
		}
		if count >= stripWidth/4 {
			sum += float64(y * count)
			weight += float64(count)
			continue
		}
		if weight >= stripWidth/2 {
			result = append(result, line{sum / weight, weight})
		}
		sum, weight = 0, 0
	}
	return result
}

// commonGap returns the most frequent distance between lines.
func commonGap(gaps []float64) float64 {
	var counts [100]int
	for _, gap := range gaps {
		if gap >= 4 && gap < float64(len(counts)-1) {
			counts[int(gap+0.5)]++
		}
	}
	best, bestCount := 0, 0
	for i := 1; i < len(counts)-1; i++ {
		if n := counts[i-1] + 2*counts[i] + counts[i+1]; n > bestCount {
			best, bestCount = i, n
		}
	}
	var near []float64
	for _, gap := range gaps {
		if math.Abs(gap-float64(best)) <= 1.5 {
			near = append(near, gap)
		}
	}
	return median(near)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(values))
	return sorted[len(sorted)/2]
}

// fives returns every five lines at even distances.
func fives(lines []line, unit float64) []crossing {
	var result []crossing
	for i := 0; i+4 < len(lines); {
		gap := (lines[i+4].y - lines[i].y) / 4
		even := gap > 0.6*unit && gap < 1.5*unit
		for k := range 4 {
			even = even && math.Abs(lines[i+k+1].y-lines[i+k].y-gap) < 0.25*gap
		}
		// A sixth line at the same distance: a wrong line above, or the staff starts there.
		if even && i+5 < len(lines) && math.Abs(lines[i+5].y-lines[i+4].y-gap) < 0.25*gap && lines[i+5].weight > lines[i].weight {
			even = false
		}
		if !even {
			i++
			continue
		}
		result = append(result, crossing{top: lines[i].y, bottom: lines[i+4].y})
		i += 5
	}
	return result
}

// continues returns the staff on which the crossing lies, if there is one.
func continues(staves []*staff, c crossing, unit float64) *staff {
	var best *staff
	bestDistance := 0.6 * unit
	for _, s := range staves {
		last := s.points[len(s.points)-1]
		if last.x == c.x || c.x-last.x > 20*unit {
			continue
		}
		slope := s.slopeAt(len(s.points)-1, 12*unit)
		distance := math.Abs(last.top+slope*(c.x-last.x)-c.top) + math.Abs(last.bottom+slope*(c.x-last.x)-c.bottom)
		if distance/2 < bestDistance {
			best, bestDistance = s, distance/2
		}
	}
	return best
}

// slopeAt is the tilt of the staff around a point, measured over the given distance.
func (s *staff) slopeAt(i int, reach float64) float64 {
	from, to := i, i
	for from > 0 && s.points[i].x-s.points[from].x < reach {
		from--
	}
	for to < len(s.points)-1 && s.points[to].x-s.points[i].x < reach {
		to++
	}
	if s.points[to].x-s.points[from].x < reach/2 {
		return 0
	}
	// Means of both halves, so a single wrong point does not matter much.
	middle := (from + to) / 2
	mean := func(points []crossing) (x, y float64) {
		for _, p := range points {
			x += p.x
			y += p.top + p.bottom
		}
		n := float64(len(points))
		return x / n, y / n / 2
	}
	x0, y0 := mean(s.points[from : middle+1])
	x1, y1 := mean(s.points[middle+1 : to+1])
	return (y1 - y0) / (x1 - x0)
}

// joinPieces joins pieces of one staff which are further apart, e.g. around thick beams.
func joinPieces(staves []*staff, unit float64) []*staff {
	slices.SortFunc(staves, func(a, b *staff) int { return int(a.points[0].x - b.points[0].x) })
	var result []*staff
	for _, s := range staves {
		if len(s.points) < 3 {
			continue
		}
		first := s.points[0]
		joined := false
		for _, r := range result {
			last := r.points[len(r.points)-1]
			distance := first.x - last.x
			if distance <= 0 || distance > 60*unit {
				continue
			}
			slope := (r.slopeAt(len(r.points)-1, 25*unit) + s.slopeAt(0, 25*unit)) / 2
			if math.Abs(last.top+slope*distance-first.top) < unit+0.02*distance {
				r.points = append(r.points, s.points...)
				joined = true
				break
			}
		}
		if !joined {
			result = append(result, s)
		}
	}
	return result
}

func (s *staff) center() float64 {
	var sum float64
	for _, p := range s.points {
		sum += p.top + p.bottom
	}
	return sum / float64(2*len(s.points))
}

// finish smooths the staff and finds out how far it reaches: clefs and barlines cover
// the lines at its ends, so the strips there do not show all five.
func (s *staff) finish(c *classes) {
	var units []float64
	for _, p := range s.points {
		units = append(units, (p.bottom-p.top)/4)
	}
	s.unit = median(units)
	s.smooth()
	first, last := s.points[0], s.points[len(s.points)-1]
	s.left = s.extend(c, first.x, -1)
	s.right = s.extend(c, last.x, 1)
}

// smooth replaces each point by the median of its neighbourhood along the tilt.
func (s *staff) smooth() {
	const reach = 4
	smoothed := make([]crossing, len(s.points))
	for i, p := range s.points {
		slope := s.slopeAt(i, 10*s.unit)
		var tops, bottoms []float64
		for _, q := range s.points[max(i-reach, 0):min(i+reach+1, len(s.points))] {
			tops = append(tops, q.top-slope*(q.x-p.x))
			bottoms = append(bottoms, q.bottom-slope*(q.x-p.x))
		}
		smoothed[i] = crossing{p.x, median(tops), median(bottoms)}
	}
	s.points = smoothed
}

// extend follows the staff to its end: as long as at least three of its lines go on.
func (s *staff) extend(c *classes, from float64, direction float64) float64 {
	end := from
	for x := from + direction; x > 0 && x < float64(c.w) && math.Abs(x-end) < 4*s.unit; x += direction {
		top, bottom := s.at(x)
		found := 0
		for k := range 5 {
			y := int(top + (bottom-top)*float64(k)/4 + 0.5)
			for dy := -1; dy <= 1; dy++ {
				if at := y + dy; at >= 0 && at < c.h && c.of[at*c.w+int(x)] == classStaff {
					found++
					break
				}
			}
		}
		if found >= 3 {
			end = x
		}
	}
	return end
}

// at returns the height of the first and last line at x, continued straight beyond the ends.
func (s *staff) at(x float64) (top, bottom float64) {
	i, _ := slices.BinarySearchFunc(s.points, x, func(p crossing, x float64) int {
		if p.x < x {
			return -1
		}
		return 1
	})
	if i > 0 && i < len(s.points) {
		a, b := s.points[i-1], s.points[i]
		share := (x - a.x) / (b.x - a.x)
		return a.top + share*(b.top-a.top), a.bottom + share*(b.bottom-a.bottom)
	}
	i = min(i, len(s.points)-1)
	p := s.points[i]
	rise := s.slopeAt(i, 15*s.unit) * (x - p.x)
	return p.top + rise, p.bottom + rise
}

// tilt is the slope of the staff at x, over a distance long enough to be steady.
func (s *staff) tilt(x float64) float64 {
	i, _ := slices.BinarySearchFunc(s.points, x, func(p crossing, x float64) int { return cmp.Compare(p.x, x) })
	return s.slopeAt(min(i, len(s.points)-1), 25*s.unit)
}

func (s *staff) height(x float64) (top, bottom, unit float64) {
	top, bottom = s.at(x)
	return top, bottom, (bottom - top) / 4
}

// scaled returns the staff in an image of another size, moved by dx and dy.
func (s *staff) scaled(factor, dx, dy float64) *staff {
	out := &staff{unit: s.unit * factor, left: s.left*factor + dx, right: s.right*factor + dx}
	for _, p := range s.points {
		out.points = append(out.points, crossing{p.x*factor + dx, p.top*factor + dy, p.bottom*factor + dy})
	}
	return out
}

// systems groups staves which are played together: a line at their left end joins them.
func systems(staves []*staff, c *classes) [][]*staff {
	var result [][]*staff
	for i, s := range staves {
		if i > 0 && joined(staves[i-1], s, c) {
			result[len(result)-1] = append(result[len(result)-1], s)
		} else {
			result = append(result, []*staff{s})
		}
	}
	return result
}

func joined(upper, lower *staff, c *classes) bool {
	if math.Abs(upper.left-lower.left) > 4*upper.unit {
		return false
	}
	left := min(upper.left, lower.left)
	for x := left - 2*upper.unit; x <= left+2*upper.unit; x++ {
		_, from := upper.at(x)
		to, _ := lower.at(x)
		covered, total := 0, 0
		for y := from + 1; y < to; y++ {
			total++
			for dx := -2; dx <= 2; dx++ {
				at := int(x) + dx
				if at >= 0 && at < c.w && int(y) >= 0 && int(y) < c.h && c.of[int(y)*c.w+at] != 0 {
					covered++
					break
				}
			}
		}
		if total > 0 && float64(covered) > 0.8*float64(total) {
			return true
		}
	}
	return false
}
