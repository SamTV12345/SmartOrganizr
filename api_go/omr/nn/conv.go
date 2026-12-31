package nn

import "math"

// filters are the weights of a convolution, packed for the kernel.
type filters struct {
	count, size int // number of filters, values per filter
	data        []float32
}

func packFilters(w *Tensor) *filters {
	f := &filters{count: w.Shape[0], size: product(w.Shape[1:])}
	f.data = make([]float32, ceil(f.count, rows)*f.size)
	out := f.data
	for from := 0; from < f.size; from += depth {
		to := min(from+depth, f.size)
		for i := 0; i < f.count; i += rows {
			packRows(out, w.F[i*f.size:], f.size, min(rows, f.count-i), from, to)
			out = out[rows*(to-from):]
		}
	}
	return f
}

type window struct {
	inH, inW, outH, outW int
	h, w                 int // size of the filter
	strideY, strideX     int
	padY, padX           int
}

func newWindow(in *Tensor, h, w int, n *node) window {
	win := window{inH: in.Shape[2], inW: in.Shape[3], h: h, w: w, strideY: 1, strideX: 1}
	if s := n.ints["strides"]; len(s) > 1 {
		win.strideY, win.strideX = s[0], s[1]
	}
	if p := n.ints["pads"]; len(p) > 1 { // the same on both sides
		win.padY, win.padX = p[0], p[1]
	}
	win.outH = (win.inH+2*win.padY-h)/win.strideY + 1
	win.outW = (win.inW+2*win.padX-w)/win.strideX + 1
	return win
}

// gather collects what the filter values from..to see at 16 neighbouring output
// positions, in the order the kernel wants.
func (w window) gather(out, in []float32, y, x, from, to int) {
	size := w.h * w.w
	for k := from; k < to; k++ {
		line := out[:cols:cols]
		out = out[cols:]
		channel, kernelY, kernelX := k/size, k%size/w.w, k%w.w
		inY := y*w.strideY + kernelY - w.padY
		if inY < 0 || inY >= w.inH {
			clear(line)
			continue
		}
		row := in[(channel*w.inH+inY)*w.inW:][:w.inW]
		inX := x*w.strideX + kernelX - w.padX
		if w.strideX == 1 && inX >= 0 && inX+cols <= w.inW {
			copy(line, row[inX:])
			continue
		}
		for q := range line {
			if at := inX + q*w.strideX; at >= 0 && at < w.inW {
				line[q] = row[at]
			} else {
				line[q] = 0
			}
		}
	}
}

func (f *filters) convolve(in, bias *Tensor, w window) *Tensor {
	batch, inSize, outSize := in.Shape[0], product(in.Shape[1:]), w.outH*w.outW
	out := &Tensor{Shape: []int{batch, f.count, w.outH, w.outW}, F: make([]float32, batch*f.count*outSize)}
	for i := range batch * f.count {
		fill(out.F[i*outSize:(i+1)*outSize], bias, i%f.count)
	}
	parallel(batch*w.outH, 1, func(start, end int) {
		seen := make([]float32, cols*depth)
		var edge [rows * cols]float32
		for line := start; line < end; line++ {
			b, y := line/w.outH, line%w.outH
			from := in.F[b*inSize : (b+1)*inSize]
			to := out.F[b*f.count*outSize:]
			for x := 0; x < w.outW; x += cols {
				f.block(to[y*w.outW+x:], from, w, y, x, outSize, seen, &edge)
			}
		}
	})
	return out
}

// fill sets a plane to the bias of its channel; not every convolution has one.
func fill(plane []float32, bias *Tensor, channel int) {
	if bias == nil {
		return
	}
	for i := range plane {
		plane[i] = bias.F[channel]
	}
}

// block computes 16 neighbouring output positions for all filters.
func (f *filters) block(out, in []float32, w window, y, x, outSize int, seen []float32, edge *[rows * cols]float32) {
	weights := f.data
	width := min(cols, w.outW-x)
	for k := 0; k < f.size; k += depth {
		count := min(depth, f.size-k)
		w.gather(seen, in, y, x, k, k+count)
		for i := 0; i < f.count; i += rows {
			height := min(rows, f.count-i)
			if height == rows && width == cols {
				kernel(count, &weights[0], &seen[0], &out[i*outSize], outSize)
			} else {
				*edge = [rows * cols]float32{}
				kernel(count, &weights[0], &seen[0], &edge[0], cols)
				for r := range height {
					for q := range width {
						out[(i+r)*outSize+q] += edge[r*cols+q]
					}
				}
			}
			weights = weights[rows*count:]
		}
	}
}

// depthwise applies one filter per channel.
func depthwise(in, weights, bias *Tensor, w window) *Tensor {
	channels := in.Shape[1]
	out := &Tensor{Shape: []int{in.Shape[0], channels, w.outH, w.outW}, F: make([]float32, in.Shape[0]*channels*w.outH*w.outW)}
	parallel(in.Shape[0]*channels, 4, func(from, to int) {
		padded := make([]float32, w.inW+2*w.padX)
		wide := make([]float32, w.inW+2*w.padX-w.w+1) // a line before its stride
		for i := from; i < to; i++ {
			filter := weights.F[i%channels*w.h*w.w:][:w.h*w.w]
			plane := out.F[i*w.outH*w.outW:][:w.outH*w.outW]
			fill(plane, bias, i%channels)
			for y := range w.inH {
				copy(padded[w.padX:], in.F[(i*w.inH+y)*w.inW:][:w.inW])
				for kernelY := range w.h {
					top := y + w.padY - kernelY
					if top < 0 || top%w.strideY != 0 || top/w.strideY >= w.outH {
						continue
					}
					line := plane[top/w.strideY*w.outW:][:w.outW]
					factors := filter[kernelY*w.w:][:w.w]
					if w.strideX == 1 {
						addFiltered(line, padded, factors)
						continue
					}
					clear(wide)
					addFiltered(wide, padded, factors)
					for x := range line {
						line[x] += wide[x*w.strideX]
					}
				}
			}
		}
	})
	return out
}

func addFiltered(line, padded, factors []float32) {
	for x, factor := range factors {
		addScaled(line, padded[x:][:len(line)], factor)
	}
}

// enlarge is a transposed convolution with filters of 2x2 and stride 2: every point
// becomes four new ones, so nothing overlaps.
func enlarge(in, weights *Tensor) *Tensor {
	from, to, h, w := in.Shape[1], weights.Shape[1], in.Shape[2], in.Shape[3]
	if weights.Shape[2] != 2 || weights.Shape[3] != 2 {
		panic("only filters of 2x2")
	}
	out := New(make([]float32, in.Shape[0]*to*4*h*w), in.Shape[0], to, 2*h, 2*w)
	parallel(in.Shape[0]*to, 1, func(first, last int) {
		for i := first; i < last; i++ {
			batch, channel := i/to, i%to
			plane := out.F[i*4*h*w:][:4*h*w]
			for c := range from {
				filter := weights.F[(c*to+channel)*4:][:4]
				for y := range h {
					upper, lower := plane[4*y*w:][:2*w], plane[(4*y+2)*w:][:2*w]
					for x, v := range in.F[((batch*from+c)*h+y)*w:][:w] {
						upper[2*x] += v * filter[0]
						upper[2*x+1] += v * filter[1]
						lower[2*x] += v * filter[2]
						lower[2*x+1] += v * filter[3]
					}
				}
			}
		}
	})
	return out
}

func averagePool(in *Tensor, w window) *Tensor {
	planes := in.Shape[0] * in.Shape[1]
	out := New(make([]float32, planes*w.outH*w.outW), in.Shape[0], in.Shape[1], w.outH, w.outW)
	for i := range out.F {
		plane, at := in.F[i/(w.outH*w.outW)*w.inH*w.inW:], i%(w.outH*w.outW)
		var sum float32
		for y := range w.h {
			for _, v := range plane[(at/w.outW*w.strideY+y)*w.inW+at%w.outW*w.strideX:][:w.w] {
				sum += v
			}
		}
		out.F[i] = sum / float32(w.h*w.w)
	}
	return out
}

// batchNorm shifts and scales every channel by what was learned.
func batchNorm(x, scale, bias, mean, variance *Tensor, epsilon float32) *Tensor {
	out := &Tensor{Shape: x.Shape, F: make([]float32, len(x.F))}
	channels := x.Shape[1]
	size := len(x.F) / x.Shape[0] / channels
	for i := range x.Shape[0] * channels {
		c := i % channels
		factor := scale.F[c] / float32(math.Sqrt(float64(variance.F[c]+epsilon)))
		shift := bias.F[c] - mean.F[c]*factor
		for k, v := range x.F[i*size:][:size] {
			out.F[i*size+k] = v*factor + shift
		}
	}
	return out
}

func maxPool(in *Tensor, w window) *Tensor {
	planes := in.Shape[0] * in.Shape[1]
	out := &Tensor{Shape: []int{in.Shape[0], in.Shape[1], w.outH, w.outW}, F: make([]float32, planes*w.outH*w.outW)}
	parallel(planes, 4, func(from, to int) {
		for i := from; i < to; i++ {
			plane := in.F[i*w.inH*w.inW:][:w.inH*w.inW]
			for at := range w.outH * w.outW {
				y, x := at/w.outW*w.strideY-w.padY, at%w.outW*w.strideX-w.padX
				top := float32(-1e38)
				for inY := max(y, 0); inY < min(y+w.h, w.inH); inY++ {
					for inX := max(x, 0); inX < min(x+w.w, w.inW); inX++ {
						top = max(top, plane[inY*w.inW+inX])
					}
				}
				out.F[i*w.outH*w.outW+at] = top
			}
		}
	})
	return out
}

func resizeNearest(in *Tensor, h, w int) *Tensor {
	inH, inW, planes := in.Shape[2], in.Shape[3], in.Shape[0]*in.Shape[1]
	out := &Tensor{Shape: []int{in.Shape[0], in.Shape[1], h, w}, F: make([]float32, planes*h*w)}
	parallel(planes, 4, func(from, to int) {
		for line := from * h; line < to*h; line++ {
			source := in.F[(line/h*inH+line%h*inH/h)*inW:][:inW]
			for x := range w {
				out.F[line*w+x] = source[x*inW/w]
			}
		}
	})
	return out
}
