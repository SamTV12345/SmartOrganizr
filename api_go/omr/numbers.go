package omr

import (
	"fmt"
	"math"
	"strings"

	"api_go/omr/nn"
)

// The reading network sees that there is a time signature or a rest over several
// measures, but it cannot tell the numbers. A small extra network reads those.

const (
	numberW       = 48 // size of the image it takes: 6 x 10 staff spaces
	numberH       = 80
	numberScale   = 8 // pixels per staff space
	minConfidence = 0.6
)

type reading struct {
	numerator, denominator int // 0 when there is none
	timeConfidence         float64
	count                  int // measures of rest
	countConfidence        float64
}

func (n networks) readNumber(s *stripe, x float64) (reading, error) {
	input := make([]float32, numberW*numberH)
	for i := range input {
		column, row := float64(i%numberW), float64(i/numberW)
		input[i] = float32(s.image.at(x+(column-numberW/2)*s.unit/numberScale, s.top+(row-5*numberScale)*s.unit/numberScale) / 255)
	}
	out, err := n.numbers.Run(map[string]*nn.Tensor{"crops": nn.New(input, 1, 1, numberH, numberW)})
	if err != nil {
		return reading{}, err
	}
	var r reading
	var numerator, denominator float64
	r.numerator, numerator = digits(out["numerator"].F)
	class, sure := likeliest(out["denominator"].F)
	r.denominator, denominator = []int{0, 1, 2, 4, 8, 16, 32}[class], sure
	r.timeConfidence = numerator * denominator
	r.count, r.countConfidence = digits(out["count"].F)
	return r, nil
}

func likeliest(scores []float32) (class int, confidence float64) {
	class = best(scores)
	var sum float64
	for _, score := range scores {
		sum += math.Exp(float64(score - scores[class]))
	}
	return class, 1 / sum
}

// digits reads a number from right-aligned digits; class 0 is "no digit".
func digits(scores []float32) (number int, confidence float64) {
	const classes = 11
	confidence = 1
	started := false
	for ; len(scores) >= classes; scores = scores[classes:] {
		class, sure := likeliest(scores[:classes])
		confidence *= sure
		if started && class == 0 || !started && class == 1 {
			return 0, confidence // a gap or a leading zero: not a number
		}
		if class > 0 {
			started = true
			number = 10*number + class - 1
		}
	}
	return number, confidence
}

func (s symbol) isBarline() bool {
	return strings.HasSuffix(s.rhythm, "barline") || strings.HasPrefix(s.rhythm, "repeat")
}

func (s symbol) isTimed() bool {
	return strings.HasPrefix(s.rhythm, "note") || strings.HasPrefix(s.rhythm, "rest")
}

func (s symbol) isMultiRest() bool {
	return strings.HasPrefix(s.rhythm, "rest_") && strings.HasSuffix(s.rhythm, "m")
}

// readNumbers completes time signatures ("timeSignature/4" becomes "timeSignature3/4")
// and rests over several measures ("rest_2m" becomes "rest_14m").
func (n networks) readNumbers(s *stripe, symbols []symbol) ([]symbol, error) {
	if err := n.readTimeSignatures(s, symbols); err != nil {
		return nil, err
	}
	measures := measuresOf(symbols)
	intervals := s.intervals(symbols)
	drop := map[int]bool{}
	for number, measure := range measures {
		rest := fullRest(symbols, measure)
		if rest < 0 {
			continue
		}
		place, known := intervalOf(intervals, number, len(measures), symbols[rest].x)
		if number >= len(intervals) && number == len(measures)-1 && s.isPhantom(symbols[rest], intervals) {
			dropRests(drop, symbols, measure, -1)
			continue
		}
		count := 0
		if known {
			var err error
			if count, err = n.countMeasures(s, symbols, measure, place, len(intervals) == len(measures)); err != nil {
				return nil, err
			}
		}
		if count == 0 && !symbols[rest].isMultiRest() {
			continue
		}
		symbols[rest].rhythm = fmt.Sprintf("rest_%dm", max(count, 1))
		for _, i := range measure { // the number of a long rest can look like "8va"
			drop[i] = strings.HasPrefix(symbols[i].rhythm, "octaveShift_")
		}
		dropRests(drop, symbols, measure, rest) // its bar is sometimes read as several rests
	}
	var result []symbol
	for i, sym := range symbols {
		if !drop[i] {
			result = append(result, sym)
		}
	}
	return result, nil
}

func dropRests(drop map[int]bool, symbols []symbol, measure []int, except int) {
	for _, i := range measure {
		drop[i] = drop[i] || i != except && (strings.HasPrefix(symbols[i].rhythm, "rest") || symbols[i].rhythm == "chord")
	}
}

// isPhantom: behind a double barline at the end of a line the network sometimes goes on
// with a rest that is not there.
func (s *stripe) isPhantom(rest symbol, intervals [][2]float64) bool {
	return rest.x > s.lastBarline(intervals)-s.unit
}

// countMeasures tells over how many measures a rest goes: by its sign and the number above
// the middle of the measure. It is 0 if nothing says so.
func (n networks) countMeasures(s *stripe, symbols []symbol, measure []int, place [2]float64, sure bool) (int, error) {
	place = s.behindSigns(symbols, measure, place)
	if sure && s.restSign(place) == singleRest {
		return 1, nil // whatever stands above it
	}
	r, err := n.readNumber(s, (place[0]+place[1])/2)
	if err != nil || r.countConfidence < minConfidence {
		return 0, err
	}
	return r.count, nil
}

func (n networks) readTimeSignatures(s *stripe, symbols []symbol) error {
	for i, sym := range symbols {
		if !strings.HasPrefix(sym.rhythm, "timeSignature/") {
			continue
		}
		r, err := n.readNumber(s, sym.x)
		if err != nil {
			return err
		}
		if r.numerator > 0 && r.denominator >= 2 && r.timeConfidence >= minConfidence {
			symbols[i].rhythm = fmt.Sprintf("timeSignature%d/%d", r.numerator, r.denominator)
		}
	}
	return nil
}

// intervalOf returns where a measure is: by its number if all barlines were found,
// otherwise by the position of its rest.
func intervalOf(intervals [][2]float64, number, measures int, x float64) (place [2]float64, known bool) {
	if len(intervals) == measures {
		return intervals[number], true
	}
	for _, interval := range intervals {
		if interval[0] <= x && x <= interval[1] {
			return interval, true
		}
	}
	return place, false
}

// behindSigns leaves out clef, key and time at the beginning of a measure.
func (s *stripe) behindSigns(symbols []symbol, measure []int, place [2]float64) [2]float64 {
	from, to := place[0], place[1]
	for _, i := range measure {
		sign := symbols[i]
		isSign := strings.HasPrefix(sign.rhythm, "clef") || strings.HasPrefix(sign.rhythm, "keySignature") || strings.HasPrefix(sign.rhythm, "timeSignature")
		if isSign && sign.x > from && sign.x < to {
			from = max(from, sign.x+1.5*s.unit)
		}
	}
	return [2]float64{from, to}
}

// measuresOf returns the indices of the symbols of each measure with notes or rests.
func measuresOf(symbols []symbol) [][]int {
	var result [][]int
	var current []int
	timed := false
	for i, s := range symbols {
		if !s.isBarline() {
			current = append(current, i)
			timed = timed || s.isTimed()
			continue
		}
		if timed {
			result = append(result, current)
		}
		current, timed = nil, false
	}
	if timed {
		result = append(result, current)
	}
	return result
}

// fullRest returns the rest that fills a measure without notes, or -1.
func fullRest(symbols []symbol, measure []int) int {
	longest := -1
	for _, i := range measure {
		s := symbols[i]
		if strings.HasPrefix(s.rhythm, "note") {
			return -1
		}
		if s.isMultiRest() {
			return i
		}
		if s.isTimed() && (longest < 0 || durationOf(s.rhythm).length > durationOf(symbols[longest].rhythm).length) {
			longest = i
		}
	}
	if longest >= 0 && durationOf(symbols[longest].rhythm).length >= whole/2 {
		return longest
	}
	return -1
}

// intervals returns from where to where each measure reaches in the image.
func (s *stripe) intervals(symbols []symbol) [][2]float64 {
	var result [][2]float64
	from := s.left
	for _, x := range append(s.barlines(), s.right) {
		if x-from > 2*s.unit {
			result = append(result, [2]float64{from, x})
		}
		from = x
	}
	// A barline or repeat right behind the clef ends no measure.
	for _, sym := range symbols {
		if sym.isTimed() {
			break
		}
		if sym.isBarline() && len(result) > 1 {
			return result[1:]
		}
	}
	return result
}

// lastBarline returns where the last measure in the image ends.
func (s *stripe) lastBarline(intervals [][2]float64) float64 {
	if len(intervals) == 0 {
		return s.right
	}
	return intervals[len(intervals)-1][1]
}

type restSign int

const (
	noRest     restSign = iota
	singleRest          // the block of a whole rest hanging from a line
	longRest            // a bar, or the blocks for two and more measures
)

// restSign looks between the outer staff lines of a measure for what stands for its rest.
// A rest over several measures is much wider or higher than the block of a whole rest.
func (s *stripe) restSign(place [2]float64) restSign {
	const above, below = 0.6, 3.4 // staff spaces; without the outer lines
	first, last, highest := -1.0, -1.0, 0.0
	for x := place[0] + s.unit; x < place[1]-s.unit; x++ {
		dark := 0.7 * s.paperAt(int(x))
		run, longest := 0, 0
		for y := s.top + above*s.unit; y <= s.top+below*s.unit; y++ {
			if s.image.at(x, y) >= dark {
				run = 0
				continue
			}
			run++
			longest = max(longest, run)
		}
		height := float64(longest) / s.unit
		if height < 0.42 { // only a staff line
			continue
		}
		if first < 0 {
			first = x
		}
		last, highest = x, max(highest, height)
	}
	switch width := (last - first) / s.unit; {
	case first < 0:
		return noRest
	case width > 0.7 && width < 2 && highest < 0.85:
		return singleRest
	}
	return longRest
}
