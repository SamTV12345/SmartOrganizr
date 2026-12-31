package omr

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"api_go/omr/nn"
)

// Reading printed text on photos of sheet music, with two small networks of PP-OCRv5
// (https://github.com/PaddlePaddle/PaddleOCR, Apache-2.0): one marks where text is, the
// other reads a line. Unlike classic text recognition they do not mistake staves for text.

// TextLine is a line of text. Places and sizes are parts of the image's width and height.
type TextLine struct {
	Text                string
	Confidence          float64 // 0 to 1
	X, Y, Width, Height float64
}

// TextReader reads text with the networks in a directory.
type TextReader struct{ dir string }

// NewTextReader returns nil if the networks are not there.
func NewTextReader(dir string) *TextReader {
	if dir == "" {
		return nil
	}
	for _, name := range []string{"textfind", "textread"} {
		if _, err := os.Stat(filepath.Join(dir, name+".onnx")); err != nil {
			return nil
		}
	}
	return &TextReader{dir: dir}
}

//go:embed letters.txt
var letterFile string

// letters are what the classes of the reading network stand for; 0 is "no letter".
var letters = append(append([]string{""}, strings.Split(strings.TrimSuffix(letterFile, "\n"), "\n")...), " ")

const (
	searchSize     = 1280 // longer side of the image in which text is searched
	lineHeight     = 48   // of the pictures for the reading network
	maxLineWidth   = 2400
	maxTextBoxes   = 200
	minCertainty   = 0.5
	textChance     = 0.3 // from which on a point counts as text
	textBoxCertain = 0.6
)

// textNetworks find lines of text and read them.
type textNetworks struct{ find, read *nn.Model }

func (r *TextReader) load() (n textNetworks, err error) {
	if n.find, err = nn.Load(filepath.Join(r.dir, "textfind.onnx")); err != nil {
		return n, err
	}
	n.read, err = nn.Load(filepath.Join(r.dir, "textread.onnx"))
	return n, err
}

// ReadText returns the lines of text on a JPEG or PNG image, from top to bottom.
func (r *TextReader) ReadText(ctx context.Context, file []byte) (lines []TextLine, err error) {
	defer func() {
		// Strange images must not take the server down.
		if problem := recover(); problem != nil {
			err = fmt.Errorf("reading text: %v", problem)
		}
	}()
	page, err := decode(file)
	if err != nil {
		return nil, err
	}
	n, err := r.load()
	if err != nil {
		return nil, err
	}
	printed, err := n.readPage(ctx, page, searchSize)
	if err != nil {
		return nil, err
	}
	for _, p := range printed {
		if p.certainty >= minCertainty && isText(p.text) {
			lines = append(lines, p.line(page))
		}
	}
	return lines, nil
}

// printed is a line of text on a page.
type printed struct {
	textBox
	text      string
	places    []float64 // of the letters in the box, 0 is its left edge and 1 its right
	certainty float64
}

// readPage returns everything that looks like text, from top to bottom. The longer the side
// of the image in which it searches, the smaller the text it finds.
func (n textNetworks) readPage(ctx context.Context, page *gray, search int) ([]printed, error) {
	boxes, err := findText(n.find, page, search)
	if err != nil {
		return nil, err
	}
	var result []printed
	// Lines are read as a whole: next to a neighbour, a word alone gets some of its letters.
	for _, box := range joinBoxes(boxes) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line, err := readLine(n.read, page, box)
		if err != nil {
			return nil, err
		}
		result = append(result, line)
	}
	return result, nil
}

// isText leaves out what single notes or stains look like.
func isText(text string) bool {
	count := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			count++
		}
	}
	return count >= 2
}

// normalized turns brightness into the input of a network, the same for all three colors.
func (g *gray) normalized(mean, deviation [3]float32) *nn.Tensor {
	size := g.w * g.h
	values := make([]float32, 3*size)
	for i, v := range g.pix {
		for c := range 3 {
			values[c*size+i] = (float32(v)/255 - mean[c]) / deviation[c]
		}
	}
	return nn.New(values, 1, 3, g.h, g.w)
}

func run(network *nn.Model, input *nn.Tensor) (*nn.Tensor, error) {
	out, err := network.Run(map[string]*nn.Tensor{"x": input})
	if err != nil {
		return nil, err
	}
	return out["fetch_name_0"], nil
}

// findText returns boxes around words or lines, in pixels of the page.
func findText(network *nn.Model, page *gray, search int) ([]textBox, error) {
	scale := min(float64(search)/float64(max(page.w, page.h)), 1)
	side := func(length int) int { return max(int(float64(length)*scale/32+0.5), 1) * 32 }
	small := page.resize(side(page.w), side(page.h))
	chances, err := run(network, small.normalized([3]float32{0.485, 0.456, 0.406}, [3]float32{0.229, 0.224, 0.225}))
	if err != nil {
		return nil, err
	}
	scaleX, scaleY := float64(page.w)/float64(small.w), float64(page.h)/float64(small.h)
	var boxes []textBox
	for _, spot := range spots(chances.F, small.w) {
		if box, ok := boxAround(spot.outline); ok && spot.certainty >= textBoxCertain && len(boxes) < maxTextBoxes {
			boxes = append(boxes, box.grown().scaled(scaleX, scaleY))
		}
	}
	return boxes, nil
}

// readLine reads the text in a box and says how certain the network is.
func readLine(network *nn.Model, page *gray, box textBox) (printed, error) {
	scores, err := run(network, box.cutOut(page, lineHeight).normalized([3]float32{0.5, 0.5, 0.5}, [3]float32{0.5, 0.5, 0.5}))
	if err != nil {
		return printed{}, err
	}
	columns, classes := scores.Shape[1], scores.Shape[2]
	if classes != len(letters) {
		return printed{}, fmt.Errorf("the network knows %d letters, not %d", classes, len(letters))
	}
	line := printed{textBox: box}
	var sum float64
	count, previous := 0, 0
	for i := range columns {
		column := scores.F[i*classes : (i+1)*classes]
		letter := best(column)
		// The same letter in neighbouring columns is one letter; an empty column separates two.
		if letter != 0 && letter != previous {
			sum += float64(column[letter])
			count++
			if line.text != "" || letters[letter] != " " {
				line.text += letters[letter]
				line.places = append(line.places, (float64(i)+0.5)/float64(columns))
			}
		}
		previous = letter
	}
	line.text, line.certainty = strings.TrimRight(line.text, " "), sum/float64(max(count, 1))
	return line, nil
}

func (p printed) line(page *gray) TextLine {
	pageW, pageH := float64(page.w), float64(page.h)
	return TextLine{
		Text: p.text, Confidence: p.certainty,
		X: max(p.left()/pageW, 0), Y: max((p.y-p.h/2)/pageH, 0), Width: p.w / pageW, Height: p.h / pageH,
	}
}
