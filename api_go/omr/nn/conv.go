package nn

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
	stride, pad          int
}

func newWindow(in *Tensor, h, w int, n *node) window {
	win := window{inH: in.Shape[2], inW: in.Shape[3], h: h, w: w, stride: 1}
	if s := n.ints["strides"]; len(s) > 0 {
		win.stride = s[0]
	}
	if p := n.ints["pads"]; len(p) > 0 {
		win.pad = p[0]
	}
	win.outH = (win.inH+2*win.pad-h)/win.stride + 1
	win.outW = (win.inW+2*win.pad-w)/win.stride + 1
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
		inY := y*w.stride + kernelY - w.pad
		if inY < 0 || inY >= w.inH {
			clear(line)
			continue
		}
		row := in[(channel*w.inH+inY)*w.inW:][:w.inW]
		inX := x*w.stride + kernelX - w.pad
		if w.stride == 1 && inX >= 0 && inX+cols <= w.inW {
			copy(line, row[inX:])
			continue
		}
		for q := range line {
			if at := inX + q*w.stride; at >= 0 && at < w.inW {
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
		plane, value := out.F[i*outSize:(i+1)*outSize], bias.F[i%f.count]
		for j := range plane {
			plane[j] = value
		}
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

// depthwise applies one filter per channel, with stride 1.
func depthwise(in, weights, bias *Tensor, w window) *Tensor {
	channels := in.Shape[1]
	out := &Tensor{Shape: []int{in.Shape[0], channels, w.outH, w.outW}, F: make([]float32, in.Shape[0]*channels*w.outH*w.outW)}
	parallel(in.Shape[0]*channels, 4, func(from, to int) {
		padded := make([]float32, w.inW+2*w.pad)
		for i := from; i < to; i++ {
			filter := weights.F[i%channels*w.h*w.w:][:w.h*w.w]
			plane := out.F[i*w.outH*w.outW:][:w.outH*w.outW]
			for j := range plane {
				plane[j] = bias.F[i%channels]
			}
			for y := range w.inH {
				copy(padded[w.pad:], in.F[(i*w.inH+y)*w.inW:][:w.inW])
				for kernelY := range w.h {
					outY := y + w.pad - kernelY
					if outY < 0 || outY >= w.outH {
						continue
					}
					line := plane[outY*w.outW:][:w.outW]
					for kernelX, factor := range filter[kernelY*w.w:][:w.w] {
						addScaled(line, padded[kernelX:][:w.outW], factor)
					}
				}
			}
		}
	})
	return out
}

func maxPool(in *Tensor, w window) *Tensor {
	planes := in.Shape[0] * in.Shape[1]
	out := &Tensor{Shape: []int{in.Shape[0], in.Shape[1], w.outH, w.outW}, F: make([]float32, planes*w.outH*w.outW)}
	parallel(planes, 4, func(from, to int) {
		for i := from; i < to; i++ {
			plane := in.F[i*w.inH*w.inW:][:w.inH*w.inW]
			for at := range w.outH * w.outW {
				y, x := at/w.outW*w.stride-w.pad, at%w.outW*w.stride-w.pad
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
