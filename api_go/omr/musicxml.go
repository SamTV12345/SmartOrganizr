package omr

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// xmlWriter collects MusicXML. All texts written are our own names and numbers.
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
		p.measure(w, measure, attributes, signs[i])
	}
	if p.number == 0 { // a part needs at least one measure
		w.add(`<measure number="1"><note><rest measure="yes"/><duration>4</duration></note></measure>`)
	}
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
	last, number, open := -1, 0, false
	for i, measure := range p.measures {
		notes := false
		for _, g := range measure {
			if g.first().isTimed() && !notes {
				notes, last = true, i
				signs[i], next = next, barSign{}
			}
			// Without notes yet, a sign at the start of a line repeats or ends the line before.
			ended := &barSign{}
			if last >= 0 {
				ended = &signs[last]
			}
			switch g.first().rhythm {
			case "repeatStart":
				next.repeatForward, number = true, 0
			case "repeatEndStart":
				ended.repeatBack, next.repeatForward, number = true, true, 0
			case "repeatEnd":
				ended.repeatBack = true
			case "bolddoublebarline":
				ended.style = "light-heavy"
			case "doublebarline":
				ended.style = "light-light"
			case "voltaStart":
				number++
				open = true
				if notes {
					signs[i].endingStart = number
				} else {
					next.endingStart = number
				}
			case "voltaStop", "voltaDiscontinue":
				if open {
					ended.endingStop = number
				}
				open = false
			}
		}
	}
	// The line above a second ending often stays open: then it covers one measure.
	for i := range signs {
		if signs[i].endingStart > 0 && !slices.ContainsFunc(signs[i:], func(s barSign) bool { return s.endingStop == signs[i].endingStart }) {
			signs[i].endingStop = signs[i].endingStart
		}
	}
	return signs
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
	// Clefs in front of the notes; others stand where they are.
	multi := 0
	for _, g := range measure {
		if g.first().isMultiRest() {
			value := strings.TrimSuffix(strings.TrimPrefix(g.first().rhythm, "rest_"), "m")
			multi, _ = strconv.Atoi(value)
		}
	}
	clef := ""
	for _, g := range measure {
		if g.first().isTimed() {
			break
		}
		if strings.HasPrefix(g.first().rhythm, "clef") {
			clef += p.clefXML(g.first().rhythm)
		}
	}
	notes := notesOf(measure, p.octaves+p.shift)
	length := 0
	for _, n := range notes {
		length = max(length, n.end())
	}

	implicit := ""
	if p.number == 0 && multi == 0 && length < p.length() {
		implicit = ` implicit="yes"`
	}
	first := p.number == 0
	p.number++
	w.add("\n"+`<measure number="%d"%s>`, p.number, implicit)
	if left := signs.left(); left != "" {
		w.add(`<barline location="left">%s</barline>`, left)
	}
	if a.key == "" {
		a.key = p.pendingKey
	}
	p.pendingKey = ""
	style := ""
	if multi > 1 {
		style = fmt.Sprintf("<measure-style><multiple-rest>%d</multiple-rest></measure-style>", multi)
	}
	divisions := ""
	if first {
		divisions = fmt.Sprintf("<divisions>%d</divisions>", whole/4/p.divide)
	}
	if all := divisions + a.key + a.time + clef + style; all != "" {
		w.add("<attributes>%s</attributes>", all)
	}
	switch {
	case multi > 0 || onlyRests(notes) && length >= p.length():
		p.wholeRest(w)
		p.last = nil
	default:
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

func onlyRests(notes []*note) bool {
	return len(notes) == 1 && notes[0].isRest()
}

func (p *partWriter) wholeRest(w *xmlWriter) {
	w.add(`<note><rest measure="yes"/><duration>%d</duration><voice>1</voice></note>`, p.length()/p.divide)
}

func (p *partWriter) voices(w *xmlWriter, measure []group, notes []*note, length int) {
	byVoice := map[int][]*note{}
	for _, n := range notes {
		byVoice[n.voice] = append(byVoice[n.voice], n)
	}
	numbers := []int{1, 2, 3, 4}
	numbers = slices.DeleteFunc(numbers, func(v int) bool { return byVoice[v] == nil })
	for _, v := range numbers {
		last := p.last
		complete(byVoice[v], slices.DeleteFunc(slices.Clone(last), func(n *note) bool { return n.voice != v }))
	}
	addAccidentals(notes, p.key)

	directions := p.directions(measure)
	time := 0
	for i, v := range numbers {
		if i > 0 && time > 0 {
			w.add("<backup><duration>%d</duration></backup>", time/p.divide)
			time = 0
		}
		for _, n := range byVoice[v] {
			if !n.chord && n.start > time {
				w.add("<forward><duration>%d</duration></forward>", (n.start-time)/p.divide)
				time = n.start
			}
			for i == 0 && len(directions) > 0 && directions[0].time <= n.start && !n.chord {
				w.add("%s", directions[0].xml)
				directions = directions[1:]
			}
			n.write(w, p.divide, len(numbers) > 1)
			if !n.chord {
				time += n.length
			}
		}
		if i == 0 {
			for _, d := range directions {
				w.add("%s", d.xml)
			}
		}
	}
	p.last = slices.DeleteFunc(notes, func(n *note) bool { return n.end() != length })
}

type direction struct {
	time int
	xml  string
}

// directions are dynamics, 8va lines and clefs between the notes.
func (p *partWriter) directions(measure []group) []direction {
	var result []direction
	seenNotes := false
	for _, g := range measure {
		seenNotes = seenNotes || g.first().isTimed()
		for _, s := range g.symbols {
			xml := ""
			switch {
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
