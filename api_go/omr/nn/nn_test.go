package nn

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"
)

func random(n int) []float32 {
	values := make([]float32, n)
	for i := range values {
		values[i] = rand.Float32()*2 - 1
	}
	return values
}

func expectClose(t *testing.T, got, want []float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d values, want %d", len(got), len(want))
	}
	for i := range got {
		if math.Abs(float64(got[i]-want[i])) > 1e-3 {
			t.Fatalf("value %d: %v, want %v", i, got[i], want[i])
		}
	}
}

// The assembly of this processor must compute the same as the plain Go version.
func TestKernel(t *testing.T) {
	for _, k := range []int{1, 7, 256} {
		a, b, start := random(rows*k), random(cols*k), random(rows*20)
		got, want := slices.Clone(start), slices.Clone(start)
		wide := func(s []float32) *[1 << 28]float32 { return (*[1 << 28]float32)(unsafe.Pointer(&s[0])) }
		kernel(k, &a[0], &b[0], &got[0], 20)
		kernelGo(k, wide(a), wide(b), wide(want), 20)
		expectClose(t, got, want)
	}
	for _, n := range []int{1, 8, 13, 64} {
		in, got := random(n), random(n)
		want := slices.Clone(got)
		addScaled(got, in, 0.5)
		for i := range want {
			want[i] += in[i] / 2
		}
		expectClose(t, got, want)
	}
}

func TestMul(t *testing.T) {
	for _, size := range [][3]int{{1, 5, 3}, {6, 16, 16}, {7, 300, 33}, {200, 17, 5}} {
		m, k, n := size[0], size[1], size[2]
		a, b, want := random(m*k), random(k*n), make([]float32, m*n)
		for i := range m {
			for j := range n {
				for p := range k {
					want[i*n+j] += a[i*k+p] * b[p*n+j]
				}
			}
		}
		expectClose(t, (&matrix{k: k, n: n, raw: b}).mul(a, m), want)
	}
}

func TestConvolutions(t *testing.T) {
	in := New(random(2*5*21*19), 2, 5, 21, 19)
	for _, c := range []struct{ filters, group, size, stride, pad int }{
		{7, 1, 3, 1, 1}, {6, 1, 1, 2, 0}, {64, 1, 7, 2, 3}, {5, 5, 7, 1, 3}, {5, 5, 5, 2, 2},
	} {
		weights := New(random(c.filters*5/c.group*c.size*c.size), c.filters, 5/c.group, c.size, c.size)
		bias := New(random(c.filters), c.filters)
		n := &node{ints: map[string][]int{"strides": {c.stride, 1}, "pads": {c.pad, c.pad, c.pad, c.pad}, "group": {c.group}}}
		m := &Model{filters: map[*Tensor]*filters{}}
		got := opConv(m, n, []*Tensor{in, weights, bias})[0]
		expectClose(t, got.F, slowConvolution(in, weights, bias, newWindow(in, c.size, c.size, n)))
	}
}

func slowConvolution(in, weights, bias *Tensor, w window) []float32 {
	var out []float32
	for b := range in.Shape[0] {
		for f := range weights.Shape[0] {
			for at := range w.outH * w.outW {
				sum := bias.F[f]
				for k := range product(weights.Shape[1:]) {
					channel, y, x := k/(w.h*w.w), k/w.w%w.h+at/w.outW*w.strideY-w.padY, k%w.w+at%w.outW*w.strideX-w.padX
					if weights.Shape[1] == 1 {
						channel = f
					}
					if y >= 0 && y < w.inH && x >= 0 && x < w.inW {
						sum += in.F[((b*in.Shape[1]+channel)*w.inH+y)*w.inW+x] * weights.F[f*product(weights.Shape[1:])+k]
					}
				}
				out = append(out, sum)
			}
		}
	}
	return out
}

func TestElementwiseRepeatsSmallDimensions(t *testing.T) {
	a, b := New([]float32{1, 2, 3, 4, 5, 6}, 2, 3), New([]float32{10, 20}, 2, 1)
	got := elementwise(a, b, func(x, y float32) float32 { return x + y })
	expectClose(t, got.F, []float32{11, 12, 13, 24, 25, 26})
}

func TestTranspose(t *testing.T) {
	got := transpose(New([]float32{1, 2, 3, 4, 5, 6}, 1, 2, 3), []int{0, 2, 1})
	expectClose(t, got.F, []float32{1, 4, 2, 5, 3, 6})
	if !slices.Equal(got.Shape, []int{1, 3, 2}) {
		t.Error(got.Shape)
	}
}

func TestErf(t *testing.T) {
	for x := -5.0; x <= 5; x += 0.013 {
		if diff := math.Abs(float64(erf(float32(x))) - math.Erf(x)); diff > 1e-6 {
			t.Fatalf("erf(%v) is off by %v", x, diff)
		}
	}
}

func TestBrokenFile(t *testing.T) {
	for _, file := range [][]byte{{0xff}, {0x3a, 0x05, 1}, {0x07}} {
		if message(file, func(int, uint64, []byte) error { return nil }) == nil {
			t.Errorf("%v accepted", file)
		}
	}
}
