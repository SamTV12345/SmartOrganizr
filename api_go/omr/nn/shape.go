package nn

func opCast(_ *Model, _ *node, in []*Tensor) []*Tensor {
	if in[0].F != nil {
		return one(in[0])
	}
	out := &Tensor{Shape: in[0].Shape, F: make([]float32, len(in[0].I))}
	for i, v := range in[0].I {
		out.F[i] = float32(v)
	}
	return one(out)
}

func opShape(_ *Model, n *node, in []*Tensor) []*Tensor {
	shape := in[0].Shape
	if end := n.ints["end"]; len(end) > 0 {
		shape = shape[:end[0]]
	}
	return one(Ints(append([]int{}, shape...), len(shape)))
}

func opReshape(_ *Model, n *node, in []*Tensor) []*Tensor {
	shape := append([]int{}, in[1].I...)
	allowZero := len(n.ints["allowzero"]) > 0 && n.ints["allowzero"][0] == 1
	size := len(in[0].F) + len(in[0].I)
	open, known := -1, 1
	for i, n := range shape {
		if n == 0 && !allowZero {
			shape[i] = in[0].Shape[i]
		}
		if n == -1 {
			open = i
		} else {
			known *= shape[i]
		}
	}
	if open >= 0 {
		shape[open] = size / known
	}
	if product(shape) != size {
		panic("sizes do not match")
	}
	return one(&Tensor{Shape: shape, F: in[0].F, I: in[0].I})
}

// option returns a setting that older files give as an attribute and newer ones as input.
func option(n *node, name string, in []*Tensor, i int) []int {
	if i < len(in) && in[i] != nil {
		return in[i].I
	}
	return n.ints[name]
}

func opSqueeze(_ *Model, n *node, in []*Tensor) []*Tensor {
	axis := option(n, "axes", in, 1)[0]
	shape := append(append([]int{}, in[0].Shape[:axis]...), in[0].Shape[axis+1:]...)
	return one(&Tensor{Shape: shape, F: in[0].F, I: in[0].I})
}

func opUnsqueeze(_ *Model, n *node, in []*Tensor) []*Tensor {
	axis := option(n, "axes", in, 1)[0]
	if axis < 0 {
		axis += len(in[0].Shape) + 1
	}
	shape := append(append(append([]int{}, in[0].Shape[:axis]...), 1), in[0].Shape[axis:]...)
	return one(&Tensor{Shape: shape, F: in[0].F, I: in[0].I})
}

func concat(axis int, in ...*Tensor) *Tensor {
	if axis < 0 {
		axis += len(in[0].Shape)
	}
	shape := append([]int{}, in[0].Shape...)
	shape[axis] = 0
	for _, t := range in {
		shape[axis] += t.Shape[axis]
	}
	out := &Tensor{Shape: shape}
	for i := range product(shape[:axis]) {
		for _, t := range in {
			size := product(t.Shape[axis:])
			if t.F != nil {
				if out.F == nil {
					out.F = make([]float32, 0, product(shape))
				}
				out.F = append(out.F, t.F[i*size:(i+1)*size]...)
			} else {
				out.I = append(out.I, t.I[i*size:(i+1)*size]...)
			}
		}
	}
	return out
}

// cut returns the elements from..to along an axis.
func cut(t *Tensor, axis, from, to int) *Tensor {
	shape := append([]int{}, t.Shape...)
	shape[axis] = to - from
	inner := product(t.Shape[axis+1:])
	block := t.Shape[axis] * inner
	out := &Tensor{Shape: shape}
	for i := range product(t.Shape[:axis]) {
		if t.F != nil {
			out.F = append(out.F, t.F[i*block+from*inner:i*block+to*inner]...)
		} else {
			out.I = append(out.I, t.I[i*block+from*inner:i*block+to*inner]...)
		}
	}
	return out
}

// opSplit splits along the last axis.
func opSplit(_ *Model, n *node, in []*Tensor) []*Tensor {
	axis := len(in[0].Shape) - 1
	var sizes []int
	if len(in) > 1 && in[1] != nil {
		sizes = in[1].I
	} else {
		for range n.outputs {
			sizes = append(sizes, in[0].Shape[axis]/len(n.outputs))
		}
	}
	var out []*Tensor
	from := 0
	for _, size := range sizes {
		out = append(out, cut(in[0], axis, from, from+size))
		from += size
	}
	return out
}

func opSlice(_ *Model, n *node, in []*Tensor) []*Tensor {
	axis := option(n, "axes", in, 3)[0]
	if axis < 0 {
		axis += len(in[0].Shape)
	}
	size := in[0].Shape[axis]
	bound := func(i int) int {
		if i < 0 {
			i += size
		}
		return min(max(i, 0), size)
	}
	if len(in) > 4 && in[4] != nil && in[4].I[0] != 1 {
		panic("only step 1")
	}
	return one(cut(in[0], axis, bound(option(n, "starts", in, 1)[0]), bound(option(n, "ends", in, 2)[0])))
}

func opGather(_ *Model, n *node, in []*Tensor) []*Tensor {
	axis := 0
	if a := n.ints["axis"]; len(a) > 0 {
		axis = a[0]
	}
	parts := make([]*Tensor, len(in[1].I))
	for i, index := range in[1].I {
		if index < 0 {
			index += in[0].Shape[axis]
		}
		parts[i] = cut(in[0], axis, index, index+1)
	}
	out := concat(axis, parts...)
	shape := append(append(append([]int{}, in[0].Shape[:axis]...), in[1].Shape...), in[0].Shape[axis+1:]...)
	return one(&Tensor{Shape: shape, F: out.F, I: out.I})
}
