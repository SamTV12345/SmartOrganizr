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
	for i, sym := range symbols {
		if !strings.HasPrefix(sym.rhythm, "timeSignature/") {
			continue
		}
		r, err := n.readNumber(s, sym.x)
		if err != nil {
			return nil, err
		}
		if r.numerator > 0 && r.denominator >= 2 && r.timeConfidence >= minConfidence {
			symbols[i].rhythm = fmt.Sprintf("timeSignature%d/%d", r.numerator, r.denominator)
		}
	}

	measures := measuresOf(symbols)
	intervals := s.intervals(symbols)
	drop := map[int]bool{}
	for number, measure := range measures {
		rest := fullRest(symbols, measure)
		if rest < 0 {
			continue
		}
		from, to := -1.0, -1.0
		if len(intervals) == len(measures) {
			from, to = intervals[number][0], intervals[number][1]
		} else {
			for _, interval := range intervals {
				if interval[0] <= symbols[rest].x && symbols[rest].x <= interval[1] {
					from, to = interval[0], interval[1]
				}
			}
		}
		count := 0
		if from >= 0 {
			for _, i := range measure { // the number is centered behind clef, key and time
				if !symbols[i].isTimed() && !strings.HasPrefix(symbols[i].rhythm, "dynamic") && symbols[i].x > from && symbols[i].x < to {
					from = max(from, symbols[i].x+1.5*s.unit)
				}
			}
			r, err := n.readNumber(s, (from+to)/2)
			if err != nil {
				return nil, err
			}
			if r.countConfidence >= minConfidence {
				count = r.count
			}
		}
		if count == 0 && !symbols[rest].isMultiRest() {
			continue
		}
		symbols[rest].rhythm = fmt.Sprintf("rest_%dm", max(count, 1))
		for _, i := range measure { // the bar of such a rest is sometimes read as several rests
			if i != rest && (strings.HasPrefix(symbols[i].rhythm, "rest") || symbols[i].rhythm == "chord") {
				drop[i] = true
			}
		}
	}
	var result []symbol
	for i, sym := range symbols {
		if !drop[i] {
			result = append(result, sym)
		}
	}
	return result, nil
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
