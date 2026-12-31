package nn

import (
	"math"
	"slices"
)

// Tensor holds either numbers (F) or indices and shapes (I), row by row.
type Tensor struct {
	Shape []int
	F     []float32
	I     []int
}

// New returns a tensor over the given values.
func New(values []float32, shape ...int) *Tensor { return &Tensor{Shape: shape, F: values} }

// Ints returns a tensor of indices.
func Ints(values []int, shape ...int) *Tensor { return &Tensor{Shape: shape, I: values} }

func product(shape []int) int {
	size := 1
	for _, n := range shape {
		size *= n
	}
	return size
}

func (t *Tensor) dim(i int) int {
	if i < 0 {
		i += len(t.Shape)
	}
	return t.Shape[i]
}

// strides returns by how much the position changes per step in each dimension.
func strides(shape []int) []int {
	result := make([]int, len(shape))
	step := 1
	for i := len(shape) - 1; i >= 0; i-- {
		result[i] = step
		step *= shape[i]
	}
	return result
}

// view calls visit for every index of shape with the position it has under the
// given strides; the innermost dimension is left to visit.
func view(shape []int, steps [2][]int, visit func(out int, at [2]int)) {
	last := len(shape) - 1
	index := make([]int, len(shape))
	at := [2]int{}
	for out := 0; ; out += shape[last] {
		visit(out, at)
		d := last - 1
		for ; d >= 0; d-- {
			index[d]++
			at[0] += steps[0][d]
			at[1] += steps[1][d]
			if index[d] < shape[d] {
				break
			}
			at[0] -= steps[0][d] * shape[d]
			at[1] -= steps[1][d] * shape[d]
			index[d] = 0
		}
		if d < 0 {
			return
		}
	}
}

// elementwise applies f to two tensors, repeating dimensions of size 1.
func elementwise(a, b *Tensor, f func(x, y float32) float32) *Tensor {
	if len(b.F) == 1 && len(a.Shape) >= len(b.Shape) {
		y := b.F[0]
		return each(a, func(x float32) float32 { return f(x, y) })
	}
	if len(a.F) == len(b.F) && slices.Equal(a.Shape, b.Shape) {
		out := &Tensor{Shape: a.Shape, F: make([]float32, len(a.F))}
		parallel(len(a.F), 1<<15, func(from, to int) {
			for i, x := range a.F[from:to] {
				out.F[from+i] = f(x, b.F[from+i])
			}
		})
		return out
	}
	if len(a.Shape) == 4 && len(a.F) > 0 && slices.Equal(b.Shape, []int{1, a.Shape[1], 1, 1}) {
		return perChannel(a, b, f)
	}
	rank := max(len(a.Shape), len(b.Shape), 1)
	shape := make([]int, rank)
	var steps [2][]int
	for k, t := range []*Tensor{a, b} {
		steps[k] = make([]int, rank)
		own := strides(t.Shape)
		for i, n := range t.Shape {
			d := rank - len(t.Shape) + i
			if n != 1 {
				steps[k][d] = own[i]
			}
			shape[d] = max(shape[d], n)
		}
	}
	for i := range shape {
		shape[i] = max(shape[i], 1)
	}
	out := &Tensor{Shape: shape, F: make([]float32, product(shape))}
	if len(a.F) == 0 || len(b.F) == 0 {
		return out
	}
	stepA, stepB, n := steps[0][rank-1], steps[1][rank-1], shape[rank-1]
	view(shape, steps, func(from int, at [2]int) {
		x, y := at[0], at[1]
		for i := range out.F[from : from+n] {
			out.F[from+i] = f(a.F[x], b.F[y])
			x += stepA
			y += stepB
		}
	})
	return out
}

// perChannel applies f to pictures (a) and one value for each of their channels (b).
func perChannel(a, b *Tensor, f func(x, y float32) float32) *Tensor {
	out := &Tensor{Shape: a.Shape, F: make([]float32, len(a.F))}
	size := a.Shape[2] * a.Shape[3]
	parallel(len(a.F)/size, 1, func(from, to int) {
		for i := from; i < to; i++ {
			y, target := b.F[i%len(b.F)], out.F[i*size:(i+1)*size]
			for k, x := range a.F[i*size : (i+1)*size] {
				target[k] = f(x, y)
			}
		}
	})
	return out
}

func each(a *Tensor, f func(float32) float32) *Tensor {
	out := &Tensor{Shape: a.Shape, F: make([]float32, len(a.F))}
	parallel(len(a.F), 1<<15, func(from, to int) {
		for i, v := range a.F[from:to] {
			out.F[from+i] = f(v)
		}
	})
	return out
}

func transpose(a *Tensor, perm []int) *Tensor {
	own := strides(a.Shape)
	shape, step := make([]int, len(perm)), make([]int, len(perm))
	for i, p := range perm {
		shape[i], step[i] = a.Shape[p], own[p]
	}
	out := &Tensor{Shape: shape, F: make([]float32, len(a.F))}
	if len(a.F) == 0 {
		return out
	}
	// The first dimension larger than 1 is shared out to the CPUs.
	first := 0
	for first < len(shape)-2 && shape[first] == 1 {
		first++
	}
	inner, innerSteps := shape[first+1:], step[first+1:]
	size, last := product(inner), len(inner)-1
	parallel(shape[first], 8, func(from, to int) {
		for k := from; k < to; k++ {
			target := out.F[k*size : (k+1)*size]
			view(inner, [2][]int{innerSteps, innerSteps}, func(to int, at [2]int) {
				from := k*step[first] + at[0]
				for i := range target[to : to+inner[last]] {
					target[to+i] = a.F[from]
					from += innerSteps[last]
				}
			})
		}
	})
	return out
}

// The error function from a table; exact enough for float32 and much faster.
const erfSteps = 2048 // per 1

var erfTable = func() []float32 {
	table := make([]float32, 4*erfSteps+2)
	for i := range table {
		table[i] = float32(math.Erf(float64(i) / erfSteps))
	}
	return table
}()

func erf(x float32) float32 {
	at := x * erfSteps
	if x < 0 {
		at = -at
	}
	if at >= 4*erfSteps {
		return float32(math.Copysign(1, float64(x)))
	}
	i := int(at)
	y := erfTable[i] + (at-float32(i))*(erfTable[i+1]-erfTable[i])
	if x < 0 {
		return -y
	}
	return y
}

func softmax(values []float32) {
	top := float32(math.Inf(-1))
	for _, v := range values {
		top = max(top, v)
	}
	var sum float32
	for i, v := range values {
		values[i] = float32(math.Exp(float64(v - top)))
		sum += values[i]
	}
	for i := range values {
		values[i] /= sum
	}
}
