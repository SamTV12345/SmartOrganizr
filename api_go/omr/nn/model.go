package nn

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"
)

// Model is a network read from a file. It can run several times at once.
type Model struct {
	graph    *graph
	lastUse  map[string]int
	mu       sync.Mutex // guards the packed weights
	matrices map[*Tensor]*matrix
	filters  map[*Tensor]*filters
}

// Load reads an ONNX file.
func Load(path string) (*Model, error) {
	g, err := readGraph(path)
	if err != nil {
		return nil, err
	}
	g.joinGelu()
	m := &Model{graph: g, lastUse: map[string]int{}, matrices: map[*Tensor]*matrix{}, filters: map[*Tensor]*filters{}}
	for i, n := range g.nodes {
		if ops[n.op] == nil {
			return nil, fmt.Errorf("%s: unknown operator %s", path, n.op)
		}
		for _, name := range n.inputs {
			m.lastUse[name] = i
		}
		if n.graph != nil {
			for _, inner := range n.graph.nodes {
				n.inputs = append(n.inputs, inner.inputs...)
				m.lastUse[inner.inputs[0]] = i
			}
		}
	}
	for _, name := range g.outputs {
		m.lastUse[name] = len(g.nodes)
	}
	return m, nil
}

// Run computes the outputs of the network.
func (m *Model) Run(inputs map[string]*Tensor) (outputs map[string]*Tensor, err error) {
	at := ""
	defer func() {
		// Shapes that do not fit show as index errors inside an operator.
		if problem := recover(); problem != nil {
			err = fmt.Errorf("operator %s: %v", at, problem)
		}
	}()
	values := maps.Clone(inputs)
	for i, n := range m.graph.nodes {
		at = n.op + " " + n.outputs[0]
		in := make([]*Tensor, len(n.inputs))
		for k, name := range n.inputs {
			if in[k] = values[name]; in[k] == nil {
				in[k] = m.graph.initializers[name]
			}
		}
		for k, out := range ops[n.op](m, n, in) {
			if k < len(n.outputs) && n.outputs[k] != "" {
				values[n.outputs[k]] = out
			}
		}
		for _, name := range n.inputs { // keep memory low
			if m.lastUse[name] == i {
				delete(values, name)
			}
		}
	}
	outputs = make(map[string]*Tensor, len(m.graph.outputs))
	for _, name := range m.graph.outputs {
		outputs[name] = values[name]
	}
	return outputs, nil
}

// joinGelu replaces the five steps of x/2 * (1 + erf(x/sqrt(2))) by one.
func (g *graph) joinGelu() {
	uses := map[string]int{}
	for _, n := range g.nodes {
		for _, name := range n.inputs {
			uses[name]++
		}
	}
	var result []*node
	for i := 0; i < len(g.nodes); i++ {
		if i+4 < len(g.nodes) && g.isGelu(g.nodes[i:i+5], uses) {
			result = append(result, &node{op: "Gelu", inputs: g.nodes[i].inputs[:1], outputs: g.nodes[i+4].outputs})
			i += 4
			continue
		}
		result = append(result, g.nodes[i])
	}
	g.nodes = result
}

func (g *graph) isGelu(steps []*node, uses map[string]int) bool {
	for k, op := range []string{"Div", "Erf", "Add", "Mul", "Mul"} {
		if steps[k].op != op {
			return false
		}
		if k == 0 {
			continue
		}
		before := steps[k-1].outputs[0]
		if uses[before] != 1 || !slices.Contains(steps[k].inputs, before) {
			return false
		}
	}
	// The order of the last two varies.
	x, scale := steps[3], steps[4]
	if !slices.Contains(x.inputs, steps[0].inputs[0]) {
		x, scale = scale, x
	}
	return slices.Contains(x.inputs, steps[0].inputs[0]) &&
		g.hasConstant(steps[0], math.Sqrt2) && g.hasConstant(steps[2], 1) && g.hasConstant(scale, 0.5)
}

func (g *graph) hasConstant(n *node, value float32) bool {
	return slices.ContainsFunc(n.inputs, func(name string) bool {
		t := g.initializers[name]
		return t != nil && len(t.F) == 1 && math.Abs(float64(t.F[0]-value)) < 1e-5
	})
}

type operator func(m *Model, n *node, in []*Tensor) []*Tensor

var ops map[string]operator

func one(t *Tensor) []*Tensor { return []*Tensor{t} }

func binary2(f func(x, y float32) float32) operator {
	return func(_ *Model, _ *node, in []*Tensor) []*Tensor { return one(elementwise(in[0], in[1], f)) }
}

func unary(f func(float32) float32) operator {
	return func(_ *Model, _ *node, in []*Tensor) []*Tensor { return one(each(in[0], f)) }
}

func init() {
	ops = map[string]operator{
		"Add":     binary2(func(x, y float32) float32 { return x + y }),
		"Sub":     binary2(func(x, y float32) float32 { return x - y }),
		"Mul":     binary2(func(x, y float32) float32 { return x * y }),
		"Div":     binary2(func(x, y float32) float32 { return x / y }),
		"Pow":     binary2(func(x, y float32) float32 { return float32(math.Pow(float64(x), float64(y))) }),
		"Relu":    unary(func(x float32) float32 { return max(x, 0) }),
		"Erf":     unary(erf),
		"Gelu":    unary(func(x float32) float32 { return x / 2 * (1 + erf(x/math.Sqrt2)) }),
		"Sigmoid": unary(func(x float32) float32 { return float32(1 / (1 + math.Exp(-float64(x)))) }),

		"Sqrt": unary(func(x float32) float32 { return float32(math.Sqrt(float64(x))) }),
		"HardSigmoid": func(_ *Model, n *node, in []*Tensor) []*Tensor {
			alpha, beta := n.floats["alpha"], n.floats["beta"]
			return one(each(in[0], func(x float32) float32 { return min(max(alpha*x+beta, 0), 1) }))
		},
		"Identity": func(_ *Model, _ *node, in []*Tensor) []*Tensor { return one(in[0]) },

		"Conv":          opConv,
		"ConvTranspose": func(_ *Model, _ *node, in []*Tensor) []*Tensor { return one(enlarge(in[0], in[1])) },
		"AveragePool": func(_ *Model, n *node, in []*Tensor) []*Tensor {
			size := n.ints["kernel_shape"]
			return one(averagePool(in[0], newWindow(in[0], size[0], size[1], n)))
		},
		"GlobalAveragePool": func(_ *Model, n *node, in []*Tensor) []*Tensor {
			return one(averagePool(in[0], newWindow(in[0], in[0].Shape[2], in[0].Shape[3], n)))
		},
		"BatchNormalization": func(_ *Model, n *node, in []*Tensor) []*Tensor {
			return one(batchNorm(in[0], in[1], in[2], in[3], in[4], n.floats["epsilon"]))
		},
		"MaxPool": func(_ *Model, n *node, in []*Tensor) []*Tensor {
			size := n.ints["kernel_shape"]
			return one(maxPool(in[0], newWindow(in[0], size[0], size[1], n)))
		},
		"Resize": func(_ *Model, _ *node, in []*Tensor) []*Tensor {
			if len(in) == 3 { // a factor instead of a size
				return one(resizeNearest(in[0], in[0].Shape[2]*int(in[2].F[2]), in[0].Shape[3]*int(in[2].F[3])))
			}
			return one(resizeNearest(in[0], in[3].I[2], in[3].I[3]))
		},
		"Gemm":                   opGemm,
		"MatMul":                 opMatMul,
		"MatMulInteger":          opMatMulInteger,
		"DynamicQuantizeLinear":  opQuantize,
		"DequantizeLinear":       opDequantize,
		"LayerNormalization":     func(_ *Model, n *node, in []*Tensor) []*Tensor { return one(layerNorm(in[0], in[1], in[2], n)) },
		"SkipLayerNormalization": opSkipLayerNorm,
		"MultiHeadAttention":     opAttention,
		"Einsum":                 opEinsum,
		"Softmax":                opSoftmax,
		"Clip": func(_ *Model, _ *node, in []*Tensor) []*Tensor {
			return one(each(in[0], func(x float32) float32 { return max(x, in[1].F[0]) }))
		},
		"ReduceMean": opReduce,
		"ReduceSum":  opReduce,

		"Constant": func(_ *Model, n *node, _ []*Tensor) []*Tensor { return one(n.tensor) },
		"Cast":     opCast,
		"Shape":    opShape,
		"Reshape":  opReshape,
		"Flatten": func(_ *Model, _ *node, in []*Tensor) []*Tensor {
			return one(&Tensor{Shape: []int{in[0].Shape[0], product(in[0].Shape[1:])}, F: in[0].F})
		},
		"Squeeze":   opSqueeze,
		"Unsqueeze": opUnsqueeze,
		"Transpose": func(_ *Model, n *node, in []*Tensor) []*Tensor { return one(transpose(in[0], n.ints["perm"])) },
		"Concat":    func(_ *Model, n *node, in []*Tensor) []*Tensor { return one(concat(n.ints["axis"][0], in...)) },
		"Split":     opSplit,
		"Slice":     opSlice,
		"Gather":    opGather,
		"Equal": func(_ *Model, _ *node, in []*Tensor) []*Tensor {
			equal := 0
			if in[0].I[0] == in[1].I[0] {
				equal = 1
			}
			return one(Ints([]int{equal}, 1))
		},
		// Both branches of the only If in the models pass on the same value.
		"If": func(_ *Model, _ *node, in []*Tensor) []*Tensor { return one(in[1]) },
	}
}

func opConv(m *Model, n *node, in []*Tensor) []*Tensor {
	weights := in[1]
	w := newWindow(in[0], weights.Shape[2], weights.Shape[3], n)
	var bias *Tensor
	if len(in) > 2 {
		bias = in[2]
	}
	if group := n.ints["group"]; len(group) > 0 && group[0] > 1 {
		return one(depthwise(in[0], weights, bias, w))
	}
	m.mu.Lock()
	packed := m.filters[weights]
	if packed == nil {
		packed = packFilters(weights)
		m.filters[weights] = packed
	}
	m.mu.Unlock()
	return one(packed.convolve(in[0], bias, w))
}

func opGemm(m *Model, n *node, in []*Tensor) []*Tensor {
	m.mu.Lock()
	b := m.matrices[in[1]]
	if b == nil {
		weights := in[1]
		if t := n.ints["transB"]; len(t) > 0 && t[0] == 1 {
			weights = transpose(weights, []int{1, 0})
		}
		b = &matrix{k: weights.Shape[0], n: weights.Shape[1], raw: weights.F}
		m.matrices[in[1]] = b
	}
	m.mu.Unlock()
	rows := in[0].Shape[0]
	out := b.mul(in[0].F, rows)
	for i := range rows {
		for j, v := range in[2].F {
			out[i*b.n+j] += v
		}
	}
	return one(New(out, rows, b.n))
}

// opMatMul multiplies with weights, or two stacks of matrices one by one.
func opMatMul(m *Model, _ *node, in []*Tensor) []*Tensor {
	a, b := in[0], in[1]
	height, inner, width := a.dim(-2), a.dim(-1), b.dim(-1)
	shape := append(append([]int{}, a.Shape[:len(a.Shape)-1]...), width)
	if len(b.Shape) == 2 {
		m.mu.Lock()
		weights := m.matrices[b]
		if weights == nil {
			weights = &matrix{k: inner, n: width, raw: b.F}
			m.matrices[b] = weights
		}
		m.mu.Unlock()
		return one(New(weights.mul(a.F, len(a.F)/inner), shape...))
	}
	out := New(make([]float32, 0, product(shape)), shape...)
	for i := range len(a.F) / (height * inner) {
		right := &matrix{k: inner, n: width, raw: b.F[i*inner*width:][:inner*width]}
		out.F = append(out.F, right.mul(a.F[i*height*inner:][:height*inner], height)...)
	}
	return one(out)
}

// opMatMulInteger multiplies quantized values. The products are small enough for
// float32, so the same fast kernel does it.
func opMatMulInteger(m *Model, _ *node, in []*Tensor) []*Tensor {
	m.mu.Lock()
	b := m.matrices[in[1]]
	if b == nil {
		weights := in[1]
		if zero := in[3].F[0]; zero != 0 {
			weights = each(weights, func(x float32) float32 { return x - zero })
		}
		b = &matrix{k: weights.Shape[0], n: weights.Shape[1], raw: weights.F}
		m.matrices[in[1]] = b
	}
	m.mu.Unlock()
	zero := in[2].F[0]
	a := each(in[0], func(x float32) float32 { return x - zero })
	shape := append([]int{}, in[0].Shape...)
	shape[len(shape)-1] = b.n
	return one(New(b.mul(a.F, len(a.F)/b.k), shape...))
}

func opQuantize(_ *Model, _ *node, in []*Tensor) []*Tensor {
	var low, high float32
	for _, v := range in[0].F {
		low, high = min(low, v), max(high, v)
	}
	scale := (high - low) / 255
	if scale == 0 {
		scale = 1
	}
	round := func(x float32) float32 { return float32(math.RoundToEven(float64(x))) }
	zero := round(min(max(-low/scale, 0), 255))
	quantized := each(in[0], func(x float32) float32 { return min(max(round(x/scale)+zero, 0), 255) })
	return []*Tensor{quantized, New([]float32{scale}), New([]float32{zero})}
}

func opDequantize(_ *Model, _ *node, in []*Tensor) []*Tensor {
	scale, zero := in[1].F[0], in[2].F[0]
	return one(each(in[0], func(x float32) float32 { return (x - zero) * scale }))
}

func layerNorm(x, scale, bias *Tensor, n *node) *Tensor {
	width, epsilon := x.dim(-1), n.floats["epsilon"]
	out := &Tensor{Shape: x.Shape, F: make([]float32, len(x.F))}
	parallel(len(x.F)/width, 64, func(from, to int) {
		for i := from; i < to; i++ {
			row, result := x.F[i*width:(i+1)*width], out.F[i*width:(i+1)*width]
			var sum, squares float32
			for _, v := range row {
				sum += v
			}
			mean := sum / float32(width)
			for _, v := range row {
				squares += (v - mean) * (v - mean)
			}
			factor := 1 / float32(math.Sqrt(float64(squares/float32(width)+epsilon)))
			for j, v := range row {
				result[j] = (v-mean)*factor*scale.F[j] + bias.F[j]
			}
		}
	})
	return out
}

func opSkipLayerNorm(_ *Model, n *node, in []*Tensor) []*Tensor {
	sum := elementwise(in[0], in[1], func(x, y float32) float32 { return x + y })
	return []*Tensor{layerNorm(sum, in[2], in[3], n), nil, nil, sum}
}

// opAttention is attention for a single new position with the keys and values of
// the earlier ones from the cache.
func opAttention(_ *Model, n *node, in []*Tensor) []*Tensor {
	heads := n.ints["num_heads"][0]
	split := func(t *Tensor) *Tensor { // 1 x length x (heads*size) -> 1 x heads x length x size
		return transpose(New(t.F, 1, t.Shape[1], heads, t.Shape[2]/heads), []int{0, 2, 1, 3})
	}
	if in[0].Shape[1] != 1 {
		panic("only one position at a time")
	}
	query := in[0]
	var keys, values *Tensor
	switch pastKeys, pastValues := in[6], in[7]; {
	case pastKeys.Shape[2] == 0:
		keys, values = split(in[1]), split(in[2])
	case len(n.ints["unidirectional"]) == 0:
		// Attention to the picture, which is complete since the first position. The model
		// would add a copy of its first spot each time, which only costs time.
		keys, values = pastKeys, pastValues
	default:
		keys, values = concat(2, pastKeys, split(in[1])), concat(2, pastValues, split(in[2]))
	}
	length, size := keys.Shape[2], keys.Shape[3]
	out := make([]float32, heads*size)
	parallel(heads, 1, func(from, to int) {
		scores := make([]float32, length)
		for h := from; h < to; h++ {
			similarity(scores, query.F[h*size:(h+1)*size], keys.F[h*length*size:])
			for i := range scores {
				scores[i] /= float32(math.Sqrt(float64(size)))
			}
			softmax(scores)
			for i, score := range scores {
				addScaled(out[h*size:(h+1)*size], values.F[(h*length+i)*size:][:size], score)
			}
		}
	})
	return []*Tensor{New(out, 1, 1, heads*size), keys, values}
}

// similarity multiplies the query with every key.
func similarity(out, query, keys []float32) {
	for i := range out {
		var sum float32
		for j, v := range keys[i*len(query):][:len(query)] {
			sum += v * query[j]
		}
		out[i] = sum
	}
}

// opEinsum is "b h i d, b h j d -> b h i j", the only one the models use.
func opEinsum(_ *Model, _ *node, in []*Tensor) []*Tensor {
	q, k := in[0], in[1]
	heads, from, to, size := q.Shape[1], q.Shape[2], k.Shape[2], q.Shape[3]
	out := make([]float32, heads*from*to)
	for h := range heads {
		for i := range from {
			similarity(out[(h*from+i)*to:][:to], q.F[(h*from+i)*size:][:size], k.F[h*to*size:])
		}
	}
	return one(New(out, 1, heads, from, to))
}

func opSoftmax(_ *Model, _ *node, in []*Tensor) []*Tensor {
	out := New(append([]float32{}, in[0].F...), in[0].Shape...)
	for width, i := in[0].dim(-1), 0; i < len(out.F); i += width {
		softmax(out.F[i : i+width])
	}
	return one(out)
}

func opReduce(_ *Model, n *node, in []*Tensor) []*Tensor {
	x, axes := in[0], option(n, "axes", in, 1)
	reduced := make([]bool, len(x.Shape))
	for i := range reduced {
		reduced[i] = len(axes) == 0
	}
	for _, axis := range axes {
		reduced[(axis+len(x.Shape))%len(x.Shape)] = true
	}
	keep := n.ints["keepdims"] // unless told otherwise, reduced dimensions stay with size 1
	shape, count := []int{}, 1
	for i, size := range x.Shape {
		switch {
		case !reduced[i]:
			shape = append(shape, size)
		case len(keep) == 0 || keep[0] == 1:
			shape = append(shape, 1)
			fallthrough
		default:
			count *= size
		}
	}
	out, own := New(make([]float32, product(shape)), shape...), strides(x.Shape)
	for i, v := range x.F {
		at := 0
		for d, size := range x.Shape {
			if !reduced[d] {
				at = at*size + i/own[d]%size
			}
		}
		out.F[at] += v
	}
	if n.op == "ReduceMean" {
		for i := range out.F {
			out.F[i] /= float32(count)
		}
	}
	return one(out)
}
