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

func parseTensor(b []byte) (name string, t *Tensor, err error) {
	t = &Tensor{Shape: []int{}}
	kind := 0
	var raw []byte
	var numbers []int
	err = message(b, func(field int, value uint64, data []byte) (err error) {
		switch field {
		case 1:
			t.Shape, err = varints(t.Shape, value, data)
		case 2:
			kind = int(value)
		case 4: // float_data
			if data == nil {
				t.F = append(t.F, math.Float32frombits(uint32(value)))
			}
			for ; len(data) >= 4; data = data[4:] {
				t.F = append(t.F, math.Float32frombits(binary.LittleEndian.Uint32(data)))
			}
		case 5, 7: // int32_data, int64_data
			numbers, err = varints(numbers, value, data)
		case 8:
			name = string(data)
		case 9:
			raw = data
		}
		return err
	})
	if err != nil {
		return name, nil, err
	}
	size := product(t.Shape)
	switch kind {
	case typeInt64:
		t.I = numbers
		for ; len(raw) >= 8; raw = raw[8:] {
			t.I = append(t.I, int(int64(binary.LittleEndian.Uint64(raw))))
		}
		if len(t.I) != size {
			return name, nil, fmt.Errorf("%w: size of %s", errProto, name)
		}
		return name, t, nil
	case typeFloat:
		if len(raw) > 0 {
			t.F = make([]float32, len(raw)/4)
			for i := range t.F {
				t.F[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
			}
		}
	case typeUint8, typeInt8: // quantized weights; float32 holds them exactly
		t.F = make([]float32, 0, size)
		for _, v := range raw {
			if kind == typeInt8 {
				t.F = append(t.F, float32(int8(v)))
			} else {
				t.F = append(t.F, float32(v))
			}
		}
		for _, v := range numbers {
			t.F = append(t.F, float32(v))
		}
	default:
		return name, nil, fmt.Errorf("%w: data type %d of %s", errProto, kind, name)
	}
	if len(t.F) != size {
		return name, nil, fmt.Errorf("%w: size of %s", errProto, name)
	}
	return name, t, nil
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
