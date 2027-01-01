package omr

import (
	"context"
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// What is printed around the notes and not known to the reading network: tempo marks,
// words like "Grandioso" and framed rehearsal letters. The networks for text find and read
// them, and they are put in front of the note they stand at.

const (
	markSearchSize = 1920 // small italics are missed in smaller images
	markCertainty  = 0.8
	maxMarkLength  = 60
)

type markKind int

const (
	rehearsalMark markKind = iota // in the order in which they are written
	wordsMark
	tempoMark
	trillMark
)

type mark struct {
	kind  markKind
	text  string
	tempo tempo
	x     float64 // on the page: where words begin, or the middle of the others
	below bool    // the staff
}

// tempo is a metronome mark like "♩. = 68".
type tempo struct {
	unit      string // name of the note value in MusicXML
	dotted    bool
	perMinute int
}

// Signs of our own between those of the reading network, see withMarks.
const markRhythm = "mark"

// readMarks returns the marks of each staff, and the page without them: there the reading
// network does not take them for notes, nor the number above a rest for a part of a word.
func (n textNetworks) readMarks(ctx context.Context, page *gray, staves []*staff) ([][]mark, *gray, error) {
	texts, err := n.readPage(ctx, page, markSearchSize)
	if err != nil {
		return nil, nil, err
	}
	marks, clean := make([][]mark, len(staves)), page.clone()
	for i, s := range staves {
		for _, frame := range page.frames(s, roomAbove(staves, i)) {
			text, err := readLine(n.read, page, frame.shrunk(0.3*s.unit))
			if err != nil {
				return nil, nil, err
			}
			texts = slices.DeleteFunc(texts, func(t printed) bool { return frame.holds(t.x, t.y) })
			if letters := strings.TrimSpace(text.text); text.certainty >= minCertainty && rehearsalText.MatchString(letters) {
				marks[i] = append(marks[i], mark{kind: rehearsalMark, text: letters, x: frame.x})
				clean.erase(frame, s.unit)
			}
		}
	}
	for _, text := range texts {
		i, below := staffOf(staves, text.textBox)
		if i < 0 {
			continue
		}
		found, used := page.marksIn(text, staves[i], below, i == 0)
		marks[i] = append(marks[i], found...)
		for _, box := range used.letters {
			clean.erase(box, staves[i].unit)
		}
		clean.wipe(used.note)
	}
	return marks, clean, nil
}

func roomAbove(staves []*staff, i int) float64 {
	const most = 12.0
	if i == 0 {
		return most
	}
	s := staves[i]
	x := (s.left + s.right) / 2
	_, bottom := staves[i-1].at(x)
	top, _ := s.at(x)
	return min(most, max((top-bottom)/s.unit-0.5, 0))
}

// staffOf returns the staff to which a text belongs, or -1. Usually it stands above.
func staffOf(staves []*staff, text textBox) (index int, below bool) {
	const mostAbove, mostBelow = 12.0, 8.0
	index = -1
	nearest := math.Inf(1)
	for i, s := range staves {
		if text.right() < s.left-6*s.unit || text.left() > s.right {
			continue
		}
		top, bottom, unit := s.height(min(max(text.x, s.left), s.right))
		// Measured from the middle: the box can be larger than its letters, above all with a
		// note among them.
		above, under := (top-text.y)/unit, (text.y-bottom)/unit
		if above < 0.7 && under < 0.7 {
			return -1, false // in the staff
		}
		if above > 0 && above < mostAbove && above < nearest {
			index, below, nearest = i, false, above
		}
		// Something as far from both belongs to the staff below it.
		if under > 0 && under < mostBelow && 1.7*under < nearest {
			index, below, nearest = i, true, 1.7*under
		}
	}
	return index, below
}

var (
	rehearsalText = regexp.MustCompile(`^[\p{L}\d][\p{L}\d .]{0,11}$`)
	trillText     = regexp.MustCompile(`^[tfF]r[am.~*^\-—]*$`)
	trillBehind   = regexp.MustCompile(`^(.+)\s[tf]r[~^mnwv]*$`)
	tempoText     = regexp.MustCompile(`^(.*?)=\s*(?:ca?\.?|circa)?\s*(\d{2,3})\b`)
	dynamicsText  = regexp.MustCompile(`^(?:[mpf]{1,4}|s?f{1,2}[zp]?|r?fz)\.?$`)
	ownerText     = regexp.MustCompile(`(?i)©|\(c\)|copyright|all rights|verlag|printed|www\.`)
	word          = regexp.MustCompile(`\p{L}{3,}`)
	// Shorter things that mean something: "a 2", "1.", "1.+2.", "D.C.", "D.S.", "Fl."
	shortWords = regexp.MustCompile(`^(?:a ?[23]\.?|D\. ?[CS]\.?|[A-Z]\p{Ll}{1,2}\.)$`)
)

// inkOf is what the marks of a text fill on the page.
type inkOf struct {
	letters []textBox
	note    textBox // of a metronome mark, without size if there is none
}

// marksIn tells what a text next to a staff means and what of the page it fills.
func (g *gray) marksIn(text printed, s *staff, below, first bool) (found []mark, used inkOf) {
	unit := s.unit
	if trillText.MatchString(text.text) {
		return []mark{{kind: trillMark, x: text.x, below: below}}, used
	}
	trills, text := trillsBefore(text)
	for _, x := range trills {
		found = append(found, mark{kind: trillMark, x: x, below: below})
	}
	words := text.text
	if parts := trillBehind.FindStringSubmatch(words); parts != nil { // the text ends right above a trill
		end := utf8.RuneCountInString(parts[1])
		x, _ := text.place(text.places[end+1], 0.5)
		found, text = append(found, mark{kind: trillMark, x: x, below: below}), text.part(0, end)
		words = text.text
	}
	if parts := tempoText.FindStringSubmatch(text.text); parts != nil && !below {
		if perMinute, _ := strconv.Atoi(parts[2]); perMinute >= 20 && perMinute <= 300 {
			equals := text.places[utf8.RuneCountInString(parts[1])]
			t, sign := g.noteBefore(text.textBox, equals, unit)
			t.perMinute = perMinute
			x, _ := text.place(0, 0.5)
			found, used.letters = append(found, mark{kind: tempoMark, tempo: t, x: x}), text.lettersAround(sign, equals, unit)
			used.note = sign
			words = withoutNote(parts[1])
		}
	}
	words = strings.TrimSpace(words)
	if text.certainty >= markCertainty && isMark(words) && !(first && !below && isHeading(text, words, s)) {
		found = append(found, mark{kind: wordsMark, text: words, x: text.left() + 0.1*text.h, below: below})
		if used.letters == nil {
			used.letters = []textBox{text.letters(unit)}
		}
	}
	return found, used
}

// trillsBefore separates trills that were read together with the words behind them, as in
// "trpoco rit.", and returns where they stand.
func trillsBefore(text printed) (trills []float64, rest printed) {
	letters := []rune(text.text)
	startsKnown := func(from int) bool {
		rest := string(letters[from:])
		first, _, _ := strings.Cut(rest, " ")
		return isKnown(first) || strings.HasPrefix(rest, "a tempo")
	}
	from := 0
	for !startsKnown(from) {
		switch {
		case len(letters) > from+2 && strings.ContainsRune("tf", letters[from]) && letters[from+1] == 'r':
			x, _ := text.place((text.places[from]+text.places[from+1])/2, 0.5)
			trills, from = append(trills, x), from+2
		case from > 0 && len(letters) > from+1 && strings.ContainsRune(" am~^", letters[from]): // the line of the trill
			from++
		default:
			return nil, text
		}
	}
	return trills, text.part(from, len(letters))
}

// part returns some of the letters with their part of the box.
func (p printed) part(from, to int) printed {
	left, right := 0.0, 1.0
	if from > 0 {
		left = (p.places[from-1] + p.places[from]) / 2
	}
	if to < len(p.places) {
		right = (p.places[to-1] + p.places[to]) / 2
	}
	result := printed{textBox: p.between(left, right), text: string([]rune(p.text)[from:to]), certainty: p.certainty}
	for _, place := range p.places[from:to] {
		result.places = append(result.places, (place-left)/(right-left))
	}
	return result
}

// letters is the box without what may stand behind the last letter, such as a fermata.
func (p printed) letters(unit float64) textBox {
	const lastLetter = 0.9 // spaces from its middle to where nothing of it is left
	box := p.textBox
	if n := len(p.places); n > 0 {
		if excess := (1-p.places[n-1])*box.w - lastLetter*unit; excess > 0 {
			middle := (1 - excess/box.w) / 2
			box.x, box.y = p.place(middle, 0.5)
			box.w -= excess
		}
	}
	return box
}

// lettersAround returns the letters before and behind the note of a metronome mark. What
// is below the note, often a fermata, is none of them.
func (p printed) lettersAround(note textBox, equals, unit float64) []textBox {
	letters := p.letters(unit)
	if note.w <= 0 {
		return []textBox{letters}
	}
	end := letters.w / p.w
	boxes := []textBox{p.between(equals-0.6*unit/p.w, end)}
	middle, _ := p.within(note.x, note.y)
	if before := 0.5 + (middle-note.w/2)/p.w; before > 0 {
		boxes = append(boxes, p.between(0, before))
	}
	return boxes
}

// between returns a part of the box, from 0 to 1 along the text.
func (b textBox) between(left, right float64) textBox {
	result := b
	result.x, result.y = b.place((left+right)/2, 0.5)
	result.w = b.w * (right - left)
	return result
}

// withoutNote removes what the note of a metronome mark was taken for.
func withoutNote(text string) string {
	fields := strings.Fields(text)
	for len(fields) > 0 && !word.MatchString(fields[len(fields)-1]) {
		fields = fields[:len(fields)-1]
	}
	return strings.Trim(strings.Join(fields, " "), " (")
}

func isMark(text string) bool {
	if dynamicsText.MatchString(text) || ownerText.MatchString(text) || len(text) > maxMarkLength {
		return false
	}
	return word.MatchString(text) || shortWords.MatchString(text)
}

// known are the beginnings of words that tell how to play.
var known = strings.Fields(`accel adag affet agit alla alleg amab anda anim appas arios assai bewegt breit brill
	broad calando cant coda come con cresc decr delic dim dolc dolor doppio energ espr fast feierl fest fine fließ flott frei fröh fuoco
	gemäch gius gliss graz grand grave gravi gust immer kräft lamen lang larg lebh legat legg lent lively lustig maest march marcia marsch marsz mäßig marc meno
	mister misur mod molto morendo moss moto munter muted open pesan piu più plötz poco polka pomp prest quasi rall rasch ritar ritm ritenu rubato ruhig sanft
	schnell scherz segno sempre senza sim slow soave solo soli sordin sost spirit spirito staccat straight string strepit subito swing
	tacet tango tempo ten tenera tranq trio triste tutti valse vivac vivo waltz walzer wie zart zurück`)

func isKnown(text string) bool {
	for _, field := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if slices.ContainsFunc(known, func(start string) bool { return strings.HasPrefix(field, start) }) || field == "rit" {
			return true
		}
	}
	return false
}

// isHeading tells whether a text above the first staff is a title or a name.
func isHeading(text printed, words string, s *staff) bool {
	if isKnown(words) || strings.Contains(text.text, "=") {
		return false
	}
	if text.h > 5*s.unit {
		return true
	}
	top, _ := s.at(text.x)
	near := (top-text.y)/s.unit < 5
	return !near || text.left() > s.left+0.6*(s.right-s.left)
}

// The picture in which the note of a metronome mark is looked at, in both directions.
const (
	noteCanvas       = 84  // pixels
	noteCanvasSpaces = 7.0 // staff spaces
	noteCanvasScale  = noteCanvas / noteCanvasSpaces
)

// noteBefore looks at the note in front of the "=" of a metronome mark, which stands at a
// part of the width of the box. It also returns where that note is.
func (g *gray) noteBefore(text textBox, equals, unit float64) (tempo, textBox) {
	const scale = noteCanvasScale
	area := text
	area.x, area.y = text.place(equals-(noteCanvasSpaces/2+0.3)*unit/text.w, 0.5)
	area.w, area.h = noteCanvasSpaces*unit, noteCanvasSpaces*unit
	dark := area.cutOut(g, noteCanvas).dark(darkInk, noteCanvas)
	result := tempo{unit: "quarter"}
	note, dot := noteAndDot(dark)
	if note == nil {
		return result, textBox{}
	}
	stem := stemOf(dark, *note)
	result.dotted = dot != nil && dot.left > stem-0.5*scale && dot.right > stem && dot.top > (note.top+note.bottom)/2 && dot.bottom < note.bottom+0.3*scale
	head := spotBounds{left: note.left, right: stem, top: note.bottom - 0.28*(note.bottom-note.top), bottom: note.bottom}
	switch {
	case share(dark, head.shrunk(0.3)) < 0.8:
		result.unit = "half"
	case note.right-stem > 0.4*scale:
		result.unit = "eighth"
	}
	middleX, middleY := (note.left+note.right)/2/noteCanvas, (note.top+note.bottom)/2/noteCanvas
	sign := area
	sign.x, sign.y = area.place(middleX, middleY)
	sign.w, sign.h = (note.right-note.left)/scale*unit, (note.bottom-note.top)/scale*unit
	if result.dotted {
		sign.w += 2 * (dot.right - note.right) / scale * unit
	}
	// The blurred edge belongs to it as well, but a fermata can be right below.
	sign.w += 0.4 * unit
	sign.h += 0.2 * unit
	return result, sign
}

// noteAndDot returns the last note in the canvas and the last dot. The note is nil if there
// is none right in front of the "=".
func noteAndDot(dark []float32) (note, dot *spotBounds) {
	last := func(old *spotBounds, b spotBounds) *spotBounds {
		if old != nil && old.right > b.right {
			return old
		}
		return &b
	}
	for _, spot := range spots(dark, noteCanvas) {
		b := boundsOf(spot.outline)
		height, width := (b.bottom-b.top)/noteCanvasScale, (b.right-b.left)/noteCanvasScale
		switch {
		case height > 1.7 && height < 5 && width > 0.6 && width < 2.6:
			note = last(note, b)
		case height > 0.2 && height < 0.8 && width > 0.6*height && width < 1.6*height && b.right < noteCanvas-1:
			dot = last(dot, b)
		}
	}
	if note != nil && note.right < noteCanvas-3.5*noteCanvasScale {
		return nil, dot
	}
	return note, dot
}

// stemOf returns where the stem of a note ends on the right; behind it is only a flag.
func stemOf(dark []float32, note spotBounds) float64 {
	upper := spotBounds{top: note.top, bottom: note.top + 0.65*(note.bottom-note.top)}
	end := note.right
	for x := note.right; x > note.left; x-- {
		if upper.left, upper.right = x-1, x; share(dark, upper) > 0.9 {
			break
		}
		end = x - 1
	}
	if end <= note.left+1 {
		return note.right
	}
	return end
}

// spotBounds is an upright box in a picture.
type spotBounds struct{ left, top, right, bottom float64 }

func boundsOf(points []spotPoint) spotBounds {
	b := spotBounds{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, p := range points {
		b.left, b.right, b.top, b.bottom = min(b.left, p.x), max(b.right, p.x), min(b.top, p.y), max(b.bottom, p.y)
	}
	return b
}

func (b spotBounds) shrunk(part float64) spotBounds {
	dx, dy := (b.right-b.left)*part, (b.bottom-b.top)*part
	return spotBounds{b.left + dx, b.top + dy, b.right - dx, b.bottom - dy}
}

// share is how much of a box in a square canvas is dark.
func share(dark []float32, b spotBounds) float64 {
	count, total := 0, 0
	for y := max(int(b.top), 0); y < min(int(b.bottom+0.5), noteCanvas); y++ {
		for x := max(int(b.left), 0); x < min(int(b.right+0.5), noteCanvas); x++ {
			total++
			if dark[y*noteCanvas+x] > 0 {
				count++
			}
		}
	}
	return float64(count) / float64(max(total, 1))
}

const (
	darkInk  = 0.6  // part of the paper's brightness below which something is printed in bold
	darkLine = 0.75 // the same for thin lines, which a photo blurs
)

// dark returns 1 for every pixel darker than a part of the paper and 0 for the others. The
// light can differ from one side to the other, so the paper is looked at in tiles.
func (g *gray) dark(part, unit float64) []float32 {
	tile := max(int(8*unit), 16)
	result := make([]float32, len(g.pix))
	for y := 0; y < g.h; y += tile {
		for x := 0; x < g.w; x += tile {
			right, bottom := min(x+tile, g.w), min(y+tile, g.h)
			sorted := g.crop(max(right-tile, 0), max(bottom-tile, 0), right, bottom).pix
			slices.Sort(sorted)
			limit := part * float64(sorted[len(sorted)*3/4])
			for at := y; at < bottom; at++ {
				for column := x; column < right; column++ {
					if float64(g.pix[at*g.w+column]) < limit {
						result[at*g.w+column] = 1
					}
				}
			}
		}
	}
	return result
}

// frames returns the frames around rehearsal letters above a staff.
func (g *gray) frames(s *staff, room float64) []textBox {
	const smallest, highest, widest = 1.7, 6.0, 14.0
	if room < smallest {
		return nil
	}
	left, right := max(int(s.left-5*s.unit), 0), min(int(s.right+2*s.unit), g.w)
	top, bottom := math.Inf(1), math.Inf(-1)
	for _, x := range []float64{s.left, (s.left + s.right) / 2, s.right} {
		y, _ := s.at(x)
		top, bottom = min(top, y-room*s.unit), max(bottom, y-0.2*s.unit)
	}
	area := g.crop(left, max(int(top), 0), right, min(int(bottom), g.h))
	if area.w < 2 || area.h < 2 {
		return nil
	}
	dark := area.dark(darkLine, s.unit)
	var result []textBox
	for _, spot := range spots(dark, area.w) {
		box, ok := boxAround(spot.outline)
		if !ok || box.h < smallest*s.unit || box.h > highest*s.unit || box.w < smallest*s.unit || box.w > widest*s.unit || !area.isFrame(box, dark) {
			continue
		}
		box.x, box.y = box.x+float64(left), box.y+max(math.Trunc(top), 0)
		if staffTop, _ := s.at(box.x); staffTop-box.y < room*s.unit && staffTop > box.y+box.h/2 {
			result = append(result, box)
		}
	}
	return result
}

// isFrame tells whether all four sides of a box are lines.
func (g *gray) isFrame(box textBox, dark []float32) bool {
	const steps = 24
	depth := max(int(0.15*min(box.w, box.h)), 2)
	for side := range 4 {
		covered := 0
		for i := range steps {
			along := 0.08 + 0.84*float64(i)/(steps-1)
			for d := range depth {
				across := float64(d) / []float64{box.h, box.w}[side%2]
				if side >= 2 {
					across = 1 - across
				}
				x, y := box.place(along, across)
				if side%2 == 1 {
					x, y = box.place(across, along)
				}
				if at := int(y)*g.w + int(x); x >= 0 && int(x) < g.w && at >= 0 && at < len(dark) && dark[at] > 0 {
					covered++
					break
				}
			}
		}
		if covered < steps*9/10 {
			return false
		}
	}
	return true
}

func (b textBox) shrunk(by float64) textBox { return b.grownBy(-by) }

func (b textBox) grownBy(by float64) textBox {
	b.w, b.h = b.w+2*by, b.h+2*by
	return b
}

func (g *gray) clone() *gray { return &gray{w: g.w, h: g.h, pix: slices.Clone(g.pix)} }

// wipe paints over everything in a box, even if it touches something else.
func (g *gray) wipe(box textBox) {
	if box.w <= 0 || box.h <= 0 {
		return
	}
	corners := boundsOf(box.corners())
	left, top, right, bottom := max(int(corners.left), 0), max(int(corners.top), 0), min(int(corners.right)+1, g.w), min(int(corners.bottom)+1, g.h)
	if left >= right || top >= bottom {
		return
	}
	around := g.crop(left, top, right, bottom).pix
	slices.Sort(around)
	paper := around[len(around)*9/10]
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			if box.holds(float64(x), float64(y)) {
				g.pix[y*g.w+x] = paper
			}
		}
	}
}

const eraseMargin = 0.2 // spaces around a box in which its letters may end

// erase paints over what is completely in a box: letters, but not a note that reaches into it.
func (g *gray) erase(box textBox, unit float64) {
	if box.w <= 0 || box.h <= 0 {
		return
	}
	box = box.grownBy(eraseMargin * unit)
	corners := boundsOf(box.corners())
	margin := 1.5 * unit
	left, top := max(int(corners.left-margin), 0), max(int(corners.top-margin), 0)
	area := g.crop(left, top, min(int(corners.right+margin), g.w), min(int(corners.bottom+margin), g.h))
	if area.w < 2 || area.h < 2 {
		return
	}
	for _, spot := range spots(area.dark(darkLine, unit), area.w) {
		if slices.ContainsFunc(spot.outline, func(p spotPoint) bool { return !box.holds(p.x+float64(left), p.y+float64(top)) }) {
			continue
		}
		ink := boundsOf(spot.outline)
		// Dots below the letters belong to notes.
		if _, y := box.within((ink.left+ink.right)/2+float64(left), (ink.top+ink.bottom)/2+float64(top)); y > 0.3*box.h {
			continue
		}
		blur := 0.15*unit + 1
		x0, y0, x1, y1 := max(int(ink.left-blur), 0), max(int(ink.top-blur), 0), min(int(ink.right+blur)+1, area.w), min(int(ink.bottom+blur)+1, area.h)
		around := area.crop(x0, y0, x1, y1).pix
		slices.Sort(around)
		paper := around[len(around)*9/10]
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				g.pix[(top+y)*g.w+left+x] = paper
			}
		}
	}
}

// withMarks puts the marks of a staff between what was read there.
func (s *stripe) withMarks(symbols []symbol, marks []mark) []symbol {
	slices.SortStableFunc(marks, func(a, b mark) int {
		if a.kind != b.kind {
			return int(a.kind - b.kind)
		}
		return compare(a.x, b.x)
	})
	before := map[int][]symbol{}
	for _, m := range marks {
		x := s.across(m.x)
		if m.kind == trillMark {
			if i := s.noteAt(symbols, x, 1.8); i >= 0 && !strings.Contains(symbols[i].articulation, "trill") {
				symbols[i].articulation += "_trill"
			}
			continue
		}
		i := s.startsAt(symbols, x)
		if m.kind == rehearsalMark { // belongs to a measure
			for i > 0 && !symbols[i-1].isBarline() {
				i--
			}
		}
		before[i] = append(before[i], symbol{rhythm: markRhythm, direction: m.xml(), x: x})
	}
	var result []symbol
	for i, sym := range symbols {
		result = append(append(result, before[i]...), sym)
	}
	return append(result, before[len(symbols)]...)
}

// startsAt returns the first note or rest that does not begin before x, or the last one.
func (s *stripe) startsAt(symbols []symbol, x float64) int {
	last := 0
	for i, sym := range symbols {
		if !sym.isTimed() || i > 0 && symbols[i-1].rhythm == "chord" {
			continue
		}
		if last = i; sym.x > x-1.3*s.unit {
			break
		}
	}
	return last
}

// noteAt returns the note above or below which something stands, or -1 if there is none
// within some spaces.
func (s *stripe) noteAt(symbols []symbol, x, reach float64) int {
	nearest, distance := -1, reach*s.unit
	for i, place := range s.places(symbols) {
		if away := math.Abs(place - x); strings.HasPrefix(symbols[i].rhythm, "note") && away < distance {
			nearest, distance = i, away
		}
	}
	return nearest
}

// places returns where the symbols stand. The network is vague about that, above all for
// a note that fills a measure, and can name a place on the other side of a barline.
func (s *stripe) places(symbols []symbol) []float64 {
	places := make([]float64, len(symbols))
	barline := math.Inf(-1)
	for i, sym := range symbols {
		if places[i] = sym.x; sym.isBarline() {
			barline = sym.x
		} else if sym.isTimed() {
			places[i] = max(sym.x, barline+1.5*s.unit)
		}
	}
	barline = math.Inf(1)
	for i, sym := range slices.Backward(symbols) {
		if sym.isBarline() {
			barline = sym.x
		} else if sym.isTimed() {
			places[i] = min(places[i], barline-0.5*s.unit)
		}
	}
	return places
}

func escaped(text string) string {
	var out strings.Builder
	_ = xml.EscapeText(&out, []byte(text)) // a Builder takes everything
	return out.String()
}

// xml returns the mark as MusicXML.
func (m mark) xml() string {
	placement := map[bool]string{true: "below", false: "above"}[m.below]
	content, sound := "", ""
	switch m.kind {
	case rehearsalMark:
		content = "<rehearsal>" + escaped(m.text) + "</rehearsal>"
	case tempoMark:
		dot := ""
		quarters := map[string]float64{"half": 2, "quarter": 1, "eighth": 0.5}[m.tempo.unit]
		if m.tempo.dotted {
			dot, quarters = "<beat-unit-dot/>", quarters*1.5
		}
		content = fmt.Sprintf("<metronome><beat-unit>%s</beat-unit>%s<per-minute>%d</per-minute></metronome>", m.tempo.unit, dot, m.tempo.perMinute)
		sound = fmt.Sprintf(`<sound tempo="%g"/>`, quarters*float64(m.tempo.perMinute))
	default:
		content = "<words>" + escaped(m.text) + "</words>"
	}
	return fmt.Sprintf(`<direction placement="%s"><direction-type>%s</direction-type>%s</direction>`, placement, content, sound)
}
