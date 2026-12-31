package omr

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// xmlWriter collects MusicXML. Texts from the page are escaped in marks.go; all others are
// our own names and numbers.
type xmlWriter struct{ strings.Builder }

func (w *xmlWriter) add(format string, args ...any) { fmt.Fprintf(w, format, args...) }

func writeScore(parts [][]symbol) []byte {
	w := &xmlWriter{}
	w.add(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.add(`<score-partwise version="4.0"><identification><encoding><software>SmartOrganizr</software></encoding></identification><part-list>`)
	for i := range parts {
		w.add(`<score-part id="P%d"><part-name>%d</part-name></score-part>`, i+1, i+1)
	}
	w.add(`</part-list>`)
	for i, symbols := range parts {
		w.add("\n"+`<part id="P%d">`, i+1)
		newPart(symbols).write(w)
		w.add("</part>")
	}
	w.add("</score-partwise>\n")
	return []byte(w.String())
}

// part writes the music of one instrument, measure by measure.
type partWriter struct {
	measures   [][]group
	key        int
	clef       string
	time       string
	beats      int
	beatType   int
	octaves    int // sounding above written, from clefs like the tenor's
	shift      int // the same from an 8va line
	number     int
	pendingKey string
	divide     int     // what all lengths can be divided by, to keep the numbers short
	last       []*note // of the measure before, for ties
	next       []*note // of the measure behind, for the same
}

func newPart(symbols []symbol) *partWriter {
	p := &partWriter{measures: intoMeasures(intoGroups(symbols)), beatType: 4}
	p.beats, p.beatType = timeSignature("timeSignature/4", p.untilTime(0))
	p.divide = whole / 4
	for _, s := range symbols {
		if s.isTimed() {
			p.divide = divisor(p.divide, durationOf(s.rhythm).length)
			p.divide = divisor(p.divide, durationOf(withoutTuplet(s.rhythm)).length)
		}
	}
	return p
}

func divisor(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// untilTime returns the measures from i on up to the next time signature.
func (p *partWriter) untilTime(i int) [][]group {
	for k, measure := range p.measures[i:] {
		if k > 0 && slices.ContainsFunc(measure, isTime) {
			return p.measures[i : i+k]
		}
	}
	return p.measures[i:]
}

func isTime(g group) bool { return strings.HasPrefix(g.first().rhythm, "timeSignature") }

func (p *partWriter) length() int { return p.beats * whole / p.beatType }

func (p *partWriter) write(w *xmlWriter) {
	signs := p.barSigns()
	for i, measure := range p.measures {
		for _, g := range measure {
			if isTime(g) {
				p.beats, p.beatType = timeSignature(g.first().rhythm, p.untilTime(i))
			}
		}
		repairTuplets(measure, p.length())
		setTimes(measure)
		attributes := p.changes(measure)
		if !hasNotes(measure) {
			p.keep(attributes)
			continue
		}
		p.next = nil
		if i+1 < len(p.measures) {
			p.next = p.firstNotes(p.measures[i+1])
		}
		p.measure(w, measure, attributes, signs[i])
	}
	if p.number == 0 { // a part needs at least one measure
		w.add(`<measure number="1"><note><rest measure="yes"/><duration>4</duration></note></measure>`)
	}
}

// firstNotes returns what the voices of a measure begin with. It is read ahead, because a
// slur over the barline turns out to be a tie only there.
func (p *partWriter) firstNotes(measure []group) []*note {
	setTimes(measure)
	return slices.DeleteFunc(notesOf(measure, p.octaves+p.shift), func(n *note) bool { return n.start > 0 || n.grace })
}

func hasNotes(measure []group) bool {
	return slices.ContainsFunc(measure, func(g group) bool { return g.first().isTimed() })
}

// barSign is what stands at the barlines of a measure.
type barSign struct {
	style                     string
	repeatForward, repeatBack bool
	endingStart, endingStop   int // number of the ending, 0 for none
}

// barSigns finds out to which measure repeats and endings belong. What ends something
// belongs to the last measure with notes, what starts something to the next one.
func (p *partWriter) barSigns() []barSign {
	signs := make([]barSign, len(p.measures))
	var next barSign // for the next measure with notes
	ended := &barSign{}
	number, open := 0, false
	for i, measure := range p.measures {
		started := &next
		for _, g := range measure {
			if g.first().isTimed() && started == &next {
				signs[i], next = next, barSign{}
				started, ended = &signs[i], &signs[i]
			}
			switch g.first().rhythm {
			case "voltaStart":
				number++
				open = true
				started.endingStart = number
			case "voltaStop", "voltaDiscontinue":
				if open {
					ended.endingStop = number
				}
				open = false
			case "repeatStart", "repeatEndStart":
				next.repeatForward, number = true, 0
			}
			ended.finish(g.first().rhythm)
		}
	}
	closeEndings(signs)
	return signs
}

// finish adds a sign that ends a measure.
func (s *barSign) finish(rhythm string) {
	switch rhythm {
	case "repeatEnd", "repeatEndStart":
		s.repeatBack = true
	case "bolddoublebarline":
		s.style = "light-heavy"
	case "doublebarline":
		s.style = "light-light"
	}
}

// closeEndings: the line above a second ending often stays open; then it covers one measure.
func closeEndings(signs []barSign) {
	for i := range signs {
		number := signs[i].endingStart
		if number > 0 && !slices.ContainsFunc(signs[i:], func(s barSign) bool { return s.endingStop == number }) {
			signs[i].endingStop = number
		}
	}
}

func (s barSign) left() string {
	xml := ""
	if s.endingStart > 0 {
		xml += fmt.Sprintf(`<ending number="%d" type="start"/>`, s.endingStart)
	}
	if s.repeatForward {
		xml = "<bar-style>heavy-light</bar-style>" + xml + `<repeat direction="forward"/>`
	}
	return xml
}

func (s barSign) right() string {
	xml := ""
	if s.repeatBack {
		s.style = "light-heavy"
	}
	if s.style != "" {
		xml += "<bar-style>" + s.style + "</bar-style>"
	}
	if s.endingStop > 0 {
		xml += fmt.Sprintf(`<ending number="%d" type="stop"/>`, s.endingStop)
	}
	if s.repeatBack {
		xml += `<repeat direction="backward"/>`
	}
	return xml
}

// attributes are clef, key and time signature that change at a measure.
type attributes struct{ key, time string }

// keep remembers changes in a measure without notes for the next one.
func (p *partWriter) keep(a attributes) {
	if a.time != "" {
		p.time = ""
	}
	if a.key != "" {
		p.pendingKey = a.key
	}
}

// changes returns the key and time signature if they are new.
func (p *partWriter) changes(measure []group) (a attributes) {
	for _, g := range measure {
		if value, ok := strings.CutPrefix(g.first().rhythm, "keySignature_"); ok {
			if key, _ := strconv.Atoi(value); key != p.key || p.number == 0 {
				p.key = key
				a.key = fmt.Sprintf(`<key><fifths>%d</fifths></key>`, key)
			}
		}
	}
	if time := fmt.Sprintf("%d/%d", p.beats, p.beatType); time != p.time {
		p.time = time
		a.time = fmt.Sprintf(`<time><beats>%d</beats><beat-type>%d</beat-type></time>`, p.beats, p.beatType)
	}
	return a
}

// clefXML returns a clef if it is new.
func (p *partWriter) clefXML(rhythm string) string {
	if rhythm == p.clef || rhythm == "clef_TAB5" {
		return ""
	}
	p.clef = rhythm
	fields := strings.Split(rhythm, "_")
	p.octaves = 0
	change := ""
	if len(fields) > 2 {
		p.octaves = map[string]int{"8va": 1, "8vb": -1}[fields[2]]
		change = fmt.Sprintf("<clef-octave-change>%d</clef-octave-change>", p.octaves)
	}
	return fmt.Sprintf("<clef><sign>%s</sign><line>%s</line>%s</clef>", fields[1][:1], fields[1][1:], change)
}

func (p *partWriter) measure(w *xmlWriter, measure []group, a attributes, signs barSign) {
	multi, clef := p.beginning(measure)
	notes := notesOf(measure, p.octaves+p.shift)
	length := 0
	for _, n := range notes {
		length = max(length, n.end())
	}
	divisions, implicit := "", ""
	if p.number == 0 {
		divisions = fmt.Sprintf("<divisions>%d</divisions>", whole/4/p.divide)
		if multi == 0 && length < p.length() {
			implicit = ` implicit="yes"` // a pickup
		}
	}
	p.number++
	w.add("\n"+`<measure number="%d"%s>`, p.number, implicit)
	if left := signs.left(); left != "" {
		w.add(`<barline location="left">%s</barline>`, left)
	}
	key, style := cmp.Or(a.key, p.pendingKey), ""
	p.pendingKey = ""
	if multi > 1 {
		style = fmt.Sprintf("<measure-style><multiple-rest>%d</multiple-rest></measure-style>", multi)
	}
	if all := divisions + key + a.time + clef + style; all != "" {
		w.add("<attributes>%s</attributes>", all)
	}
	if multi > 0 || onlyRests(notes) && length >= p.length() {
		p.restWithDirections(w, measure)
		p.last = nil
	} else {
		p.voices(w, measure, notes, length)
	}
	for k := 1; k < multi; k++ {
		p.number++
		w.add("</measure>\n"+`<measure number="%d">`, p.number)
		p.wholeRest(w)
	}
	if right := signs.right(); right != "" {
		w.add(`<barline location="right">%s</barline>`, right)
	}
	w.add("</measure>")
}

// beginning returns over how many measures a rest goes (0: no such rest) and the clef in
// front of the notes; clefs between them stand where they are, see directions.
func (p *partWriter) beginning(measure []group) (multi int, clef string) {
	for _, g := range measure {
		rhythm := g.first().rhythm
		if g.first().isMultiRest() {
			multi, _ = strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(rhythm, "rest_"), "m"))
		}
		if g.first().isTimed() {
			break
		}
		if strings.HasPrefix(rhythm, "clef") {
			clef += p.clefXML(rhythm)
		}
	}
	return multi, clef
}

func onlyRests(notes []*note) bool {
	return len(notes) == 1 && notes[0].isRest()
}

func (p *partWriter) wholeRest(w *xmlWriter) {
	w.add(`<note><rest measure="yes"/><duration>%d</duration><voice>1</voice></note>`, p.length()/p.divide)
}

// restWithDirections writes a rest for the whole measure with what stands before and behind it.
func (p *partWriter) restWithDirections(w *xmlWriter, measure []group) {
	directions := p.directions(measure)
	for _, d := range directions {
		if d.time == 0 {
			w.add("%s", d.xml)
		}
	}
	p.wholeRest(w)
	for _, d := range directions {
		if d.time > 0 {
			w.add("%s", d.xml)
		}
	}
}

func (p *partWriter) voices(w *xmlWriter, measure []group, notes []*note, length int) {
	byVoice := map[int][]*note{}
	for _, n := range notes {
		byVoice[n.voice] = append(byVoice[n.voice], n)
	}
	numbers := slices.Sorted(maps.Keys(byVoice))
	for _, v := range numbers {
		ofOther := func(n *note) bool { return n.voice != v }
		complete(byVoice[v], slices.DeleteFunc(slices.Clone(p.last), ofOther), slices.DeleteFunc(p.next, ofOther))
	}
	addAccidentals(notes, p.key)

	directions := p.directions(measure)
	time := 0
	for i, v := range numbers {
		if i > 0 && time > 0 {
			w.add("<backup><duration>%d</duration></backup>", time/p.divide)
		}
		time = p.voice(w, byVoice[v], directions, len(numbers) > 1)
		directions = nil // they are written with the first voice
	}
	p.last = slices.DeleteFunc(notes, func(n *note) bool { return n.end() != length })
}

// voice writes the notes of a voice and what stands between them; it returns where it ends.
func (p *partWriter) voice(w *xmlWriter, notes []*note, directions []direction, severalVoices bool) (time int) {
	for _, n := range notes {
		if n.chord {
			n.write(w, p.divide, severalVoices)
			continue
		}
		if n.start > time {
			w.add("<forward><duration>%d</duration></forward>", (n.start-time)/p.divide)
			time = n.start
		}
		for len(directions) > 0 && directions[0].time <= n.start {
			w.add("%s", directions[0].xml)
			directions = directions[1:]
		}
		n.write(w, p.divide, severalVoices)
		time += n.length
	}
	for _, d := range directions {
		w.add("%s", d.xml)
	}
	return time
}

type direction struct {
	time int
	xml  string
}

// directions are marks, dynamics, 8va lines and clefs between the notes.
func (p *partWriter) directions(measure []group) []direction {
	var result []direction
	seenNotes := false
	for _, g := range measure {
		seenNotes = seenNotes || g.first().isTimed()
		for _, s := range g.symbols {
			xml := ""
			switch {
			case s.rhythm == markRhythm:
				xml = s.direction
			case strings.HasPrefix(s.rhythm, "dynamic_") && s.rhythm != "dynamic_empty":
				xml = fmt.Sprintf(`<direction placement="below"><direction-type><dynamics><%s/></dynamics></direction-type></direction>`, strings.TrimPrefix(s.rhythm, "dynamic_"))
			case strings.HasPrefix(s.rhythm, "octaveShift"):
				xml = p.octaveShift(shiftOf(s.rhythm))
			case strings.HasPrefix(s.rhythm, "clef") && seenNotes:
				if clef := p.clefXML(s.rhythm); clef != "" {
					xml = "<attributes>" + clef + "</attributes>"
				}
			}
			if xml != "" {
				result = append(result, direction{g.start, xml})
			}
		}
	}
	return result
}

func (p *partWriter) octaveShift(octaves int) string {
	xml := ""
	shift := func(kind string) string {
		return fmt.Sprintf(`<direction><direction-type><octave-shift type="%s" size="8"/></direction-type></direction>`, kind)
	}
	if p.shift != 0 {
		xml = shift("stop")
	}
	switch p.shift = octaves; {
	case octaves > 0:
		xml += shift("down")
	case octaves < 0:
		xml += shift("up")
	}
	return xml
}

var kindNames = map[int]string{0: "breve", 1: "whole", 2: "half", 4: "quarter", 8: "eighth", 16: "16th", 32: "32nd", 64: "64th", 128: "128th"}

// notations are the signs at a note; the tag before the slash is the group MusicXML puts them in.
var notations = map[string]string{
	"accent": "articulations/accent", "accentStrong": "articulations/strong-accent", "staccato": "articulations/staccato",
	"staccatissimo": "articulations/staccatissimo", "tenuto": "articulations/tenuto", "breathMark": "articulations/breath-mark",
	"trill": "ornaments/trill-mark", "turn": "ornaments/turn", "mordent": "ornaments/mordent",
}

func (n *note) write(w *xmlWriter, divide int, severalVoices bool) {
	w.add("<note>")
	if n.grace {
		w.add("<grace/>")
	}
	if n.chord {
		w.add("<chord/>")
	}
	if n.isRest() {
		w.add("<rest/>")
	} else {
		w.add("<pitch><step>%s</step>", n.step)
		if n.alter != 0 {
			w.add("<alter>%d</alter>", n.alter)
		}
		w.add("<octave>%d</octave></pitch>", n.octave)
	}
	if !n.grace {
		w.add("<duration>%d</duration>", n.length/divide)
	}
	flag := func(set bool, xml string) {
		if set {
			w.add("%s", xml)
		}
	}
	flag(n.tieStop, `<tie type="stop"/>`)
	flag(n.tieStart, `<tie type="start"/>`)
	w.add("<voice>%d</voice><type>%s</type>%s", n.voice, kindNames[n.kind], strings.Repeat("<dot/>", n.dots))
	flag(n.accidental != "", "<accidental>"+n.accidental+"</accidental>")
	if n.actual != n.normal {
		w.add("<time-modification><actual-notes>%d</actual-notes><normal-notes>%d</normal-notes></time-modification>", n.actual, n.normal)
	}
	if severalVoices && !n.isRest() {
		w.add("<stem>%s</stem>", map[bool]string{true: "up", false: "down"}[n.voice == 1])
	}
	for level, beam := range n.beams {
		w.add(`<beam number="%d">%s</beam>`, level+1, beam)
	}
	w.add("%s</note>", n.notations())
}

func (n *note) notations() string {
	xml := ""
	flag := func(set bool, value string) {
		if set {
			xml += value
		}
	}
	flag(n.tieStop, `<tied type="stop"/>`)
	flag(n.tieStart, `<tied type="start"/>`)
	flag(n.slurStop, `<slur type="stop" number="1"/>`)
	flag(n.slurStart, `<slur type="start" number="1"/>`)
	flag(n.tupletStart, `<tuplet type="start"/>`)
	flag(n.tupletStop, `<tuplet type="stop"/>`)
	groups := map[string]string{}
	for _, name := range strings.Split(n.articulation, "_") {
		if group, tag, ok := strings.Cut(notations[name], "/"); ok {
			groups[group] += "<" + tag + "/>"
		}
	}
	for _, group := range []string{"ornaments", "articulations"} {
		flag(groups[group] != "", "<"+group+">"+groups[group]+"</"+group+">")
	}
	flag(strings.Contains(n.articulation, "fermata"), "<fermata/>")
	if xml == "" {
		return ""
	}
	return "<notations>" + xml + "</notations>"
}
