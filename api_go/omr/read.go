package omr

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"api_go/omr/nn"
)

// symbol is one step of what the reading network says, e.g. a note, a barline or a clef.
type symbol struct {
	rhythm       string // kind and length, e.g. note_8. or clef_G2
	pitch        string // e.g. C5
	lift         string // sounding accidental
	articulation string
	slur         string // slurs and beams
	position     string // voice: upper, upper2
	x            float64
	direction    string // MusicXML of a mark, see marks.go
}

const (
	none     = "." // does not apply
	empty    = "_" // applies, but there is nothing
	maxSteps = 608 // per staff
	endToken = 2
)

func (n networks) read(ctx context.Context, s *stripe) ([]symbol, error) {
	input := make([]float32, len(s.image.pix))
	for i, v := range s.image.pix {
		input[i] = (float32(v)/255 - 0.7931) / 0.1738
	}
	encoded, err := n.encoder.Run(map[string]*nn.Tensor{"input": nn.New(input, 1, 1, stripeH, stripeW)})
	if err != nil {
		return nil, err
	}
	state := newReadingState(encoded["output"])
	var result []symbol
	for step := range maxSteps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out, err := n.decoder.Run(state.inputs(step))
		if err != nil {
			return nil, err
		}
		next, ended := state.next(out)
		if ended {
			break
		}
		// A second staff that shows at the edge of the image is read on its own.
		if !strings.HasPrefix(next.position, "lower") {
			result = append(result, next)
		}
	}
	return result, nil
}

// readingState is what the decoder gets for its next step: the picture, what it said
// last, and its memory of all steps before.
type readingState struct {
	picture *nn.Tensor
	last    map[string]int
	memory  map[string]*nn.Tensor
}

const memories = 32

func newReadingState(picture *nn.Tensor) *readingState {
	state := &readingState{
		picture: picture, memory: map[string]*nn.Tensor{},
		last: map[string]int{"rhythms": 1, "pitchs": 0, "lifts": 0, "articulations": 0, "slurs": 0},
	}
	for i := range memories {
		state.memory[fmt.Sprintf("cache_in%d", i)] = nn.New([]float32{}, 1, 8, 0, 64)
	}
	return state
}

func (r *readingState) inputs(step int) map[string]*nn.Tensor {
	inputs := maps.Clone(r.memory)
	inputs["context"], inputs["cache_len"] = r.picture, nn.Ints([]int{step}, 1)
	for name, token := range r.last {
		inputs[name] = nn.Ints([]int{token}, 1, 1)
	}
	return inputs
}

// next takes over what the decoder said and returns it as a symbol.
func (r *readingState) next(out map[string]*nn.Tensor) (s symbol, ended bool) {
	size := r.picture.Shape[2] // after the first step the picture is in the memory
	r.picture = nn.New(r.picture.F[:size], 1, 1, size)
	for i := range memories {
		r.memory[fmt.Sprintf("cache_in%d", i)] = out[fmt.Sprintf("cache_out%d", i)]
	}
	for name := range r.last {
		r.last[name] = best(out["out_"+name].F)
	}
	return symbol{
		rhythm: vocabulary.rhythm[r.last["rhythms"]], pitch: vocabulary.pitch[r.last["pitchs"]], lift: vocabulary.lift[r.last["lifts"]],
		articulation: vocabulary.articulation[r.last["articulations"]], slur: vocabulary.slur[r.last["slurs"]],
		position: vocabulary.position[best(out["out_positions"].F)], x: float64(out["attention"].F[0]),
	}, r.last["rhythms"] == endToken
}

func best(scores []float32) int {
	top := 0
	for i, score := range scores {
		if score > scores[top] {
			top = i
		}
	}
	return top
}

// vocabulary lists what the numbers of the reading network mean.
var vocabulary = struct{ rhythm, pitch, lift, articulation, slur, position []string }{
	rhythm:       rhythms(),
	pitch:        pitches(),
	lift:         []string{none, empty, "#", "##", "N", "b", "bb"},
	articulation: articulations(),
	slur:         slurs(),
	position:     []string{none, "upper", "upper2", "lower", "lower2"},
}

func rhythms() []string {
	list := strings.Fields(`PAD BOS EOS chord barline doublebarline bolddoublebarline repeatStart repeatEnd repeatEndStart
		voltaStart voltaStop voltaDiscontinue clef_F3 clef_F4 clef_F5 clef_C1 clef_C2 clef_C3 clef_C4 clef_C5 clef_G1 clef_G2 clef_TAB5`)
	for key := -7; key <= 7; key++ {
		list = append(list, fmt.Sprintf("keySignature_%d", key))
	}
	for _, beat := range []int{1, 2, 3, 4, 6, 8, 12, 16, 32, 48} {
		list = append(list, fmt.Sprintf("timeSignature/%d", beat))
	}
	for measures := 2; measures <= 10; measures++ {
		list = append(list, fmt.Sprintf("rest_%dm", measures))
	}
	for _, kind := range []string{"note", "rest"} {
		for _, length := range []int{0, 1, 2, 3, 4, 5, 6, 8, 10, 12, 16, 32, 64, 128} {
			for _, grace := range []string{"", "G"} {
				for _, dots := range []string{"", ".", ".."} {
					list = append(list, fmt.Sprintf("%s_%d%s%s", kind, length, grace, dots))
				}
			}
		}
		for _, length := range []int{7, 11, 13, 18, 20, 21, 22, 24, 26, 28, 30, 34, 36, 40, 48, 56, 96} {
			list = append(list, fmt.Sprintf("%s_%d", kind, length))
		}
	}
	for _, d := range strings.Fields("pppp ppp pp p mp mf f ff fff sfz sffz fp sf fz rf rfz sfp empty") {
		list = append(list, "dynamic_"+d)
	}
	return append(list, strings.Fields(`clef_G2_8vb clef_G2_8va clef_F4_8vb clef_F4_8va octaveShift_8va octaveShift_8vb octaveShiftStop`)...)
}

func pitches() []string {
	list := []string{none, empty}
	for octave := 9; octave >= 0; octave-- {
		for _, name := range "BAGFEDC" {
			list = append(list, fmt.Sprintf("%c%d", name, octave))
		}
	}
	return list
}

func articulations() []string {
	return append([]string{none, empty}, strings.Fields(`accent accent_accentStrong accent_arpeggiate accent_arpeggiate_fermata
		accent_arpeggiate_staccato accent_arpeggiate_tenuto accent_breathMark accent_breathMark_fermata accent_fermata
		accent_fermata_tremolo accent_staccatissimo accent_staccato accent_staccato_tenuto accent_staccato_tremolo
		accent_staccato_trill accent_tenuto accent_tremolo accent_trill accentStrong accentStrong_arpeggiate
		accentStrong_arpeggiate_fermata accentStrong_arpeggiate_staccato accentStrong_arpeggiate_tenuto accentStrong_breathMark
		accentStrong_breathMark_fermata accentStrong_fermata accentStrong_fermata_tremolo accentStrong_staccatissimo
		accentStrong_staccato accentStrong_staccato_tenuto accentStrong_staccato_tremolo accentStrong_staccato_trill
		accentStrong_tenuto accentStrong_tremolo accentStrong_trill arpeggiate arpeggiate_breathMark arpeggiate_fermata
		arpeggiate_fermata_staccato arpeggiate_fermata_tenuto arpeggiate_staccatissimo arpeggiate_staccatissimo_staccato
		arpeggiate_staccato arpeggiate_staccato_tenuto arpeggiate_tenuto arpeggiate_tremolo arpeggiate_trill breathMark
		breathMark_fermata breathMark_fermata_tenuto breathMark_staccato breathMark_tenuto breathMark_tremolo breathMark_trill
		fermata fermata_staccato fermata_tenuto fermata_tremolo fermata_trill fermata_turn mordent staccatissimo
		staccatissimo_staccato staccatissimo_staccato_tenuto staccatissimo_staccato_tenuto_trill staccatissimo_tenuto staccato
		staccato_tenuto staccato_tremolo staccato_trill staccato_turn tenuto tenuto_tremolo tenuto_trill tremolo trill
		trill_turn turn
		dynamic_piu dynamic_dolce dynamic_poco dynamic_espress dynamic_subito dynamic_atempo dynamic_leggiero dynamic_pocopiu
		dynamic_sempre accent_accentStrong_tremolo accent_arpeggiate_staccatissimo accent_fermata_trill
		fermata_mordent_staccato_trill fermata_staccatissimo mordent_staccato mordent_trill`)...)
}

func slurs() []string {
	kinds := []string{"slurStart_slurStop", "slurStart", "slurStop"}
	list := append([]string{none, empty}, kinds...)
	for _, beam := range []string{"beamStart", "beamContinue", "beamStop"} {
		list = append(list, beam)
		for _, slur := range kinds {
			list = append(list, beam+"_"+slur)
		}
	}
	return list
}
