package omr

import (
	"cmp"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// whole is the length of a whole note. All common note values and tuplets divide it.
const whole = 512 * 9 * 5 * 7

type duration struct {
	length         int
	kind           int // 4 is a quarter note, 0 a double whole note
	dots           int
	actual, normal int // tuplet: actual notes in the time of normal ones
	grace          bool
}

// durationOf reads the length of "note_8.", "rest_12" or "note_8G": 8 is an eighth
// note, 12 a triplet eighth (12 of them fill a whole note), G a grace note.
func durationOf(rhythm string) duration {
	_, value, _ := strings.Cut(rhythm, "_")
	number := strings.TrimRight(value, "Gm.")
	n, _ := strconv.Atoi(number)
	d := duration{kind: n, dots: strings.Count(value, "."), actual: 1, normal: 1, grace: strings.Contains(value, "G")}
	if d.grace {
		return d
	}
	if n == 0 || strings.HasSuffix(value, "m") {
		d.kind = 1
		d.length = whole
		return d
	}
	d.length = whole / n
	if n&(n-1) != 0 {
		d.normal = 1 << (bits.Len(uint(n)) - 1)
		d.kind = d.normal
		d.actual = n
		for d.actual%2 == 0 {
			d.actual, d.normal = d.actual/2, d.normal/2
		}
	}
	for add, k := d.length/2, 0; k < d.dots; add, k = add/2, k+1 {
		d.length += add
	}
	return d
}

// withoutTuplet turns a note of a triplet, quintuplet or septuplet into a plain one.
func withoutTuplet(rhythm string) string {
	kind, value, _ := strings.Cut(rhythm, "_")
	number := strings.TrimRight(value, "Gm.")
	n, _ := strconv.Atoi(number)
	switch {
	case n == 0 || strings.HasSuffix(value, "m"):
		return rhythm
	case n%3 == 0:
		n = n / 3 * 2
	case n%5 == 0:
		n = n / 5 * 4
	case n%7 == 0:
		n = n / 7 * 4
	}
	return kind + "_" + strconv.Itoa(n) + strings.TrimPrefix(value, number)
}

// intoParts puts the staves of all systems one after the other, per instrument.
func intoParts(all [][][]symbol) [][]symbol {
	count := len(all[0])
	for _, system := range all {
		if len(system) != count {
			count = 1 // no steady score: one line of music, staff after staff
		}
	}
	parts := make([][]symbol, count)
	for _, system := range all {
		for i, staff := range system {
			i %= count
			if n := len(parts[i]); n > 0 && !endsMeasure(parts[i]) {
				// A measure can go on in the next line, but usually the barline was missed.
				parts[i] = append(parts[i], symbol{rhythm: "newline"})
			}
			parts[i] = append(parts[i], staff...)
		}
	}
	return parts
}

func endsMeasure(symbols []symbol) bool {
	for _, s := range slices.Backward(symbols) {
		if s.isBarline() {
			return true
		}
		if s.isTimed() {
			return false
		}
	}
	return false
}

// group is what starts at the same time: the notes of a chord or a single sign.
type group struct {
	symbols []symbol
	start   int // in the measure
}

func (g group) first() symbol { return g.symbols[0] }

func (g group) isNotes() bool { return g.first().isTimed() && !g.first().isMultiRest() }

func intoGroups(symbols []symbol) []group {
	var result []group
	joins := false
	for _, s := range symbols {
		if s.rhythm == "chord" {
			joins = true
			continue
		}
		n := len(result)
		// Only notes and rests form chords; other joined signs stand for themselves.
		if joins && n > 0 && result[n-1].isNotes() == (s.isTimed() && !s.isMultiRest()) {
			if !slices.ContainsFunc(result[n-1].symbols, func(o symbol) bool { return o.pitch == s.pitch && o.position == s.position }) {
				result[n-1].symbols = append(result[n-1].symbols, s)
			}
		} else {
			result = append(result, group{symbols: []symbol{s}})
		}
		joins = false
	}
	return result
}

// intoMeasures splits after each barline and decides about missed ones at line ends.
func intoMeasures(groups []group) [][]group {
	var result [][]group
	var current []group
	for _, g := range groups {
		if g.first().rhythm == "newline" {
			length := typicalLength(result)
			if length > 0 && setTimes(current) >= length {
				result, current = append(result, current), nil
			}
			continue
		}
		current = append(current, g)
		if g.first().isBarline() {
			result, current = append(result, current), nil
		}
	}
	if len(current) > 0 {
		result = append(result, current)
	}
	return result
}

func typicalLength(measures [][]group) int {
	var lengths []int
	for _, m := range measures {
		if length := setTimes(m); length > 0 {
			lengths = append(lengths, length)
		}
	}
	if len(lengths) == 0 {
		return 0
	}
	slices.Sort(lengths)
	return lengths[len(lengths)/2]
}

// setTimes finds out when each group starts and returns the length of the measure. The
// network tells only what starts together: the next group follows when the first
// sounding note ends, but not before the earlier notes of its own voice are over.
func setTimes(measure []group) int {
	time, end := 0, 0
	var sounding []int
	free := map[string]int{}
	for i := range measure {
		g := &measure[i]
		if !g.isNotes() {
			g.start = time
			continue
		}
		var lengths []int
		for _, s := range g.symbols {
			if d := durationOf(s.rhythm); d.length > 0 {
				lengths = append(lengths, d.length)
				time = max(time, free[s.position])
			}
		}
		g.start = time
		if len(lengths) == 0 {
			continue
		}
		clear := map[string]int{}
		for _, s := range g.symbols {
			if d := durationOf(s.rhythm); d.length > 0 {
				if until, ok := clear[s.position]; !ok || time+d.length < until {
					clear[s.position] = time + d.length
				}
				sounding = append(sounding, time+d.length)
				end = max(end, time+d.length)
			}
		}
		for position, until := range clear {
			free[position] = until
		}
		time = nextEnd(sounding, time)
	}
	return end
}

func nextEnd(ends []int, after int) int {
	next := 0
	for _, end := range ends {
		if end > after && (next == 0 || end < next) {
			next = end
		}
	}
	return max(next, after)
}

// expected returns the length of the measures from here on, from the time signature
// or, when its upper number was not read, from the measures themselves.
func timeSignature(rhythm string, following [][]group) (beats, beatType int) {
	upper, lower, _ := strings.Cut(strings.TrimPrefix(rhythm, "timeSignature"), "/")
	beatType, _ = strconv.Atoi(lower)
	if beatType == 0 {
		beatType = 4
	}
	if beats, _ = strconv.Atoi(upper); beats > 0 {
		return beats, beatType
	}
	length := typicalLength(following)
	if length == 0 {
		length = whole
	}
	return max((length*beatType+whole/2)/whole, 1), beatType
}

// repairTuplets removes tuplets the network saw in measures that are too short with them.
func repairTuplets(measure []group, expected int) {
	length := setTimes(measure)
	if length == 0 || length >= expected {
		return
	}
	original := make([][]symbol, len(measure))
	for i, g := range measure {
		original[i] = slices.Clone(g.symbols)
		if g.isNotes() {
			for k, s := range g.symbols {
				g.symbols[k].rhythm = withoutTuplet(s.rhythm)
			}
		}
	}
	if setTimes(measure) != expected { // that was not the reason
		for i := range measure {
			measure[i].symbols = original[i]
		}
		setTimes(measure)
	}
}

// note is a note or rest with everything MusicXML wants to know.
type note struct {
	symbol
	duration
	start, voice int
	chord        bool // sounds together with the note before
	step         string
	octave       int
	alter        int
	accidental   string
	beams        []string // per level, from the eighth beam on
	beam         string   // begin, continue or end
	slurStart    bool
	slurStop     bool
	tieStart     bool
	tieStop      bool
	tupletStart  bool
	tupletStop   bool
}

func (n *note) end() int { return n.start + n.length }

func (n *note) isRest() bool { return n.step == "" }

// notesOf turns the groups of a measure into notes with voices. Chords come lowest note
// first; notes of different length that start together go to different voices.
func notesOf(measure []group, octaves int) []*note {
	var result []*note
	busy := map[int]int{} // voice -> end of its last note
	for _, g := range measure {
		if strings.HasPrefix(g.first().rhythm, "octaveShift") {
			octaves = shiftOf(g.first().rhythm)
		}
		if !g.isNotes() {
			continue
		}
		var last *note
		for _, n := range g.notes(octaves) {
			if last != nil && last.joins(n) {
				if n.isRest() || last.isRest() {
					continue
				}
				n.chord, n.voice = true, last.voice
			} else {
				n.voice = freeVoice(busy, n)
			}
			busy[n.voice] = max(busy[n.voice], n.end())
			result = append(result, n)
			last = n
		}
	}
	return result
}

// notes returns the notes and rests of a group, those of one chord next to each other.
func (g group) notes(octaves int) []*note {
	var notes []*note
	for _, s := range g.symbols {
		n := &note{
			symbol: s, duration: durationOf(s.rhythm), start: g.start, beam: beamOf(s.slur),
			slurStart: strings.Contains(s.slur, "slurStart"), slurStop: strings.Contains(s.slur, "slurStop"),
		}
		if len(s.pitch) == 2 && strings.HasPrefix(s.rhythm, "note") {
			n.step, n.octave = s.pitch[:1], int(s.pitch[1]-'0')+octaves
			n.alter = map[string]int{"#": 1, "##": 2, "b": -1, "bb": -2}[s.lift]
		}
		if n.isRest() && n.grace {
			continue // a rest without length
		}
		notes = append(notes, n)
	}
	slices.SortStableFunc(notes, func(a, b *note) int {
		return cmp.Or(cmp.Compare(a.position, b.position), -boolCompare(a.grace, b.grace), cmp.Compare(a.length, b.length), cmp.Compare(a.height(), b.height()))
	})
	return notes
}

// joins tells whether both notes belong to the same chord.
func (n *note) joins(o *note) bool {
	return n.position == o.position && n.length == o.length && n.grace == o.grace
}

func boolCompare(a, b bool) int {
	if a == b {
		return 0
	}
	if a {
		return 1
	}
	return -1
}

func (n *note) height() int { return 7*n.octave + strings.Index("CDEFGAB", n.step) }

func freeVoice(busy map[int]int, n *note) int {
	preferred := 1
	if n.position == "upper2" {
		preferred = 2
	}
	for _, voice := range []int{preferred, 1, 2, 3, 4} {
		if busy[voice] <= n.start {
			return voice
		}
	}
	return preferred
}

func beamOf(slur string) string {
	switch {
	case strings.Contains(slur, "beamStart"):
		return "begin"
	case strings.Contains(slur, "beamContinue"):
		return "continue"
	case strings.Contains(slur, "beamStop"):
		return "end"
	}
	return ""
}

func shiftOf(rhythm string) int {
	switch rhythm {
	case "octaveShift_8va":
		return 1
	case "octaveShift_8vb":
		return -1
	}
	return 0
}

// complete adds what follows from the neighbours of a note: beams, tuplets and ties.
// The notes are those of one voice, in order; last are the final notes of the measure
// before, next the first ones of the measure behind.
func complete(voice, last, next []*note) {
	var chords [][]*note
	for _, n := range voice {
		if n.chord {
			chords[len(chords)-1] = append(chords[len(chords)-1], n)
		} else {
			chords = append(chords, []*note{n})
		}
	}
	addBeams(chords)
	addTuplets(chords)
	previous := last
	for _, chord := range chords {
		if !chord[0].grace {
			addTies(previous, chord)
			previous = chord
		}
	}
	addTies(previous, next)
}

// addTies: the network does not tell ties from slurs. A slur to the same pitch is a tie.
func addTies(from, to []*note) {
	for _, a := range from {
		for _, b := range to {
			if (a.slurStart || a.tieStart) && b.slurStop && !a.isRest() && !b.isRest() && a.height() == b.height() && a.alter == b.alter {
				a.slurStart, b.slurStop, a.tieStart, b.tieStop = false, false, true, true
				break
			}
		}
	}
}

func beamLevels(n *note) int {
	if n.isRest() || n.kind < 8 {
		return 0
	}
	return bits.Len(uint(n.kind)) - 3
}

// addBeams completes the main beam the network tells with the inner ones, which
// follow from the note values.
func addBeams(chords [][]*note) {
	var beamed []*note
	for _, chord := range chords {
		n := chord[0]
		state := ""
		for _, other := range chord {
			state = cmp.Or(state, other.beam)
		}
		if n.isRest() && len(beamed) > 0 {
			continue // beams can reach over a rest
		}
		canContinue := state != "" && beamLevels(n) > 0
		if !canContinue || state == "begin" || len(beamed) > 0 && beamed[0].grace != n.grace {
			joinBeams(beamed)
			beamed = nil
		}
		if canContinue {
			beamed = append(beamed, n)
		}
		if state == "end" {
			joinBeams(beamed)
			beamed = nil
		}
	}
	joinBeams(beamed)
}

// joinBeams connects notes under one main beam on all levels.
func joinBeams(notes []*note) {
	if len(notes) < 2 {
		return
	}
	for i, n := range notes {
		for level := 1; level <= beamLevels(n); level++ {
			before := i > 0 && beamLevels(notes[i-1]) >= level
			after := i < len(notes)-1 && beamLevels(notes[i+1]) >= level
			n.beams = append(n.beams, beamValue(before, after, i == 0))
		}
	}
}

func beamValue(before, after, first bool) string {
	switch {
	case before && after:
		return "continue"
	case before:
		return "end"
	case after:
		return "begin"
	case first:
		return "forward hook"
	}
	return "backward hook"
}

// addTuplets marks where tuplets begin and end: when their notes add up to a plain note value.
func addTuplets(chords [][]*note) {
	var open [][]*note
	length := 0
	finish := func() {
		if len(open) > 1 {
			open[0][0].tupletStart, open[len(open)-1][0].tupletStop = true, true
		}
		open, length = nil, 0
	}
	for _, chord := range chords {
		n := chord[0]
		if n.grace {
			continue
		}
		if len(open) > 0 && open[0][0].actual != n.actual {
			finish()
		}
		if n.actual == 1 {
			continue
		}
		open = append(open, chord)
		length += n.length
		if len(open) > 1 && length > 0 && whole%length == 0 && bits.OnesCount(uint(whole/length)) == 1 {
			finish()
		}
	}
	finish()
}

// addAccidentals finds out which signs have to be printed: the network tells what sounds.
func addAccidentals(notes []*note, key int) {
	names := map[int]string{-2: "flat-flat", -1: "flat", 0: "natural", 1: "sharp", 2: "double-sharp"}
	current := map[int]int{}
	ordered := slices.Clone(notes)
	slices.SortStableFunc(ordered, func(a, b *note) int {
		return cmp.Or(cmp.Compare(a.start, b.start), -boolCompare(a.grace, b.grace))
	})
	for _, n := range ordered {
		if n.isRest() || n.tieStop {
			continue
		}
		valid, ok := current[n.height()]
		if !ok {
			valid = keyAlter(n.step, key)
		}
		if n.alter != valid {
			n.accidental = names[n.alter]
		}
		current[n.height()] = n.alter
	}
}

func keyAlter(step string, key int) int {
	if key > 0 && strings.Contains("FCGDAEB"[:key], step) {
		return 1
	}
	if key < 0 && strings.Contains("BEADGCF"[:-key], step) {
		return -1
	}
	return 0
}
