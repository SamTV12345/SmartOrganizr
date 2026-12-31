// Package nn runs the neural networks of the sheet music recognition in plain Go.
// It knows exactly the ONNX operators these networks use, not the whole standard.
package nn

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
)

// ONNX data types used by the models.
const (
	typeFloat = 1
	typeUint8 = 2
	typeInt8  = 3
	typeInt32 = 6
	typeInt64 = 7
)

type node struct {
	op      string
	inputs  []string
	outputs []string
	ints    map[string][]int
	floats  map[string]float32
	text    map[string]string
	tensor  *Tensor // attribute "value" of Constant
	graph   *graph  // attribute "else_branch" of If, see opIf
}

type graph struct {
	nodes        []*node
	initializers map[string]*Tensor
	outputs      []string
}

var errProto = errors.New("invalid ONNX file")

// message calls visit for every field of a protobuf message. Numbers arrive in value,
// strings, bytes and nested messages in data.
func message(b []byte, visit func(field int, value uint64, data []byte) error) error {
	for len(b) > 0 {
		key, n := binary.Uvarint(b)
		if n <= 0 {
			return errProto
		}
		b = b[n:]
		var value uint64
		var data []byte
		switch key & 7 {
		case 0:
			if value, n = binary.Uvarint(b); n <= 0 {
				return errProto
			}
			b = b[n:]
		case 1:
			if len(b) < 8 {
				return errProto
			}
			value, b = binary.LittleEndian.Uint64(b), b[8:]
		case 2:
			size, n := binary.Uvarint(b)
			if n <= 0 || uint64(len(b)-n) < size {
				return errProto
			}
			data, b = b[n:n+int(size)], b[n+int(size):]
		case 5:
			if len(b) < 4 {
				return errProto
			}
			value, b = uint64(binary.LittleEndian.Uint32(b)), b[4:]
		default:
			return errProto
		}
		if err := visit(int(key>>3), value, data); err != nil {
			return err
		}
	}
	return nil
}

// varints appends the value of a repeated number field, packed or not.
func varints(list []int, value uint64, data []byte) ([]int, error) {
	if data == nil {
		return append(list, int(int64(value))), nil
	}
	for len(data) > 0 {
		v, n := binary.Uvarint(data)
		if n <= 0 {
			return nil, errProto
		}
		list, data = append(list, int(int64(v))), data[n:]
	}
	return list, nil
}

// rawTensor is a tensor as it stands in the file: the numbers are in one of three fields.
type rawTensor struct {
	name    string
	shape   []int
	kind    int
	floats  []float32
	numbers []int
	bytes   []byte
}

func (t *rawTensor) field(field int, value uint64, data []byte) (err error) {
	switch field {
	case 1:
		t.shape, err = varints(t.shape, value, data)
	case 2:
		t.kind = int(value)
	case 4: // float_data
		if data == nil {
			t.floats = append(t.floats, math.Float32frombits(uint32(value)))
		}
		t.floats = append(t.floats, floats(data)...)
	case 5, 7: // int32_data, int64_data
		t.numbers, err = varints(t.numbers, value, data)
	case 8:
		t.name = string(data)
	case 9:
		t.bytes = data
	}
	return err
}

func floats(data []byte) []float32 {
	result := make([]float32, len(data)/4)
	for i := range result {
		result[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
	}
	return result
}

func parseTensor(b []byte) (name string, t *Tensor, err error) {
	raw := rawTensor{shape: []int{}}
	if err := message(b, raw.field); err != nil {
		return raw.name, nil, err
	}
	t = &Tensor{Shape: raw.shape}
	switch raw.kind {
	case typeInt64:
		t.I = raw.numbers
		for i := 0; i+8 <= len(raw.bytes); i += 8 {
			t.I = append(t.I, int(int64(binary.LittleEndian.Uint64(raw.bytes[i:]))))
		}
	case typeInt32:
		t.I = raw.numbers
		for i := 0; i+4 <= len(raw.bytes); i += 4 {
			t.I = append(t.I, int(int32(binary.LittleEndian.Uint32(raw.bytes[i:]))))
		}
	case typeFloat:
		t.F = append(raw.floats, floats(raw.bytes)...)
	case typeUint8, typeInt8:
		t.F = raw.quantized()
	default:
		return raw.name, nil, fmt.Errorf("%w: data type %d of %s", errProto, raw.kind, raw.name)
	}
	if len(t.F)+len(t.I) != product(t.Shape) {
		return raw.name, nil, fmt.Errorf("%w: size of %s", errProto, raw.name)
	}
	return raw.name, t, nil
}

// quantized returns weights stored as bytes; float32 holds them exactly.
func (t *rawTensor) quantized() []float32 {
	result := make([]float32, 0, len(t.bytes)+len(t.numbers))
	for _, v := range t.bytes {
		if t.kind == typeInt8 {
			result = append(result, float32(int8(v)))
		} else {
			result = append(result, float32(v))
		}
	}
	for _, v := range t.numbers {
		result = append(result, float32(v))
	}
	return result
}

func (n *node) parseAttribute(b []byte) error {
	var name string
	var ints []int
	return errors.Join(message(b, func(field int, value uint64, data []byte) (err error) {
		switch field { // name is always written first
		case 1:
			name = string(data)
		case 2:
			n.floats[name] = math.Float32frombits(uint32(value))
		case 3:
			n.ints[name] = []int{int(int64(value))}
		case 4:
			n.text[name] = string(data)
		case 5:
			_, n.tensor, err = parseTensor(data)
		case 6:
			if name == "else_branch" {
				n.graph, err = parseGraph(data)
			}
		case 8:
			ints, err = varints(ints, value, data)
			n.ints[name] = ints
		}
		return err
	}))
}

func parseNode(b []byte) (*node, error) {
	n := &node{ints: map[string][]int{}, floats: map[string]float32{}, text: map[string]string{}}
	return n, message(b, func(field int, _ uint64, data []byte) error {
		switch field {
		case 1:
			n.inputs = append(n.inputs, string(data))
		case 2:
			n.outputs = append(n.outputs, string(data))
		case 4:
			n.op = string(data)
		case 5:
			return n.parseAttribute(data)
		}
		return nil
	})
}

func parseGraph(b []byte) (*graph, error) {
	g := &graph{initializers: map[string]*Tensor{}}
	return g, message(b, func(field int, _ uint64, data []byte) error {
		switch field {
		case 1:
			n, err := parseNode(data)
			g.nodes = append(g.nodes, n)
			return err
		case 5:
			name, t, err := parseTensor(data)
			g.initializers[name] = t
			return err
		case 12: // output: only its name (field 1) matters
			return message(data, func(field int, _ uint64, name []byte) error {
				if field == 1 {
					g.outputs = append(g.outputs, string(name))
				}
				return nil
			})
		}
		return nil
	})
}

func readGraph(path string) (*graph, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var g *graph
	err = message(file, func(field int, _ uint64, data []byte) (err error) {
		if field == 7 {
			g, err = parseGraph(data)
		}
		return err
	})
	if err == nil && g == nil {
		err = errProto
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return g, nil
}
