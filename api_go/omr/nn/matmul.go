package nn

import (
	"runtime"
	"sync"
)

// Matrix multiplication the usual fast way: the matrices are cut into small panels
// that fit the CPU cache, and a kernel in assembly multiplies panel by panel.
const (
	rows      = 6   // of the kernel's block of the result
	cols      = 16  // of the kernel's block of the result
	depth     = 256 // elements of the inner dimension per panel, so a panel fits the L1 cache
	blockRows = 96  // rows per unit of work, a multiple of rows
)

// kernel adds a (rows x k, column by column) times b (k x cols, row by row) to c.
func kernelGo(k int, a, b, c *[1 << 28]float32, stride int) {
	for i := range rows {
		out := c[i*stride : i*stride+cols : i*stride+cols]
		for p := range k {
			factor := a[p*rows+i]
			for j, v := range b[p*cols : p*cols+cols : p*cols+cols] {
				out[j] += factor * v
			}
		}
	}
}

// parallel splits 0..n into chunks and works on them with all CPUs.
func parallel(n, chunk int, work func(from, to int)) {
	workers := min(runtime.GOMAXPROCS(0), (n+chunk-1)/chunk)
	if workers <= 1 {
		if n > 0 {
			work(0, n)
		}
		return
	}
	var next int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				mu.Lock()
				from := next
				next += chunk
				mu.Unlock()
				if from >= n {
					return
				}
				work(from, min(from+chunk, n))
			}
		})
	}
	wg.Wait()
}

// matrix is a k x n matrix for multiplying from the right.
type matrix struct {
	k, n int
	raw  []float32 // row by row
	once sync.Once
	data []float32 // packed: per depth block, per panel of cols columns: row by row
}

func ceil(n, step int) int { return (n + step - 1) / step * step }

func (b *matrix) pack() {
	b.data = make([]float32, b.k*ceil(b.n, cols))
	out := b.data
	for from := 0; from < b.k; from += depth {
		to := min(from+depth, b.k)
		for j := 0; j < b.n; j += cols {
			width := min(cols, b.n-j)
			for p := from; p < to; p++ {
				copy(out[:cols], b.raw[p*b.n+j:p*b.n+j+width])
				out = out[cols:]
			}
		}
	}
}

// packRows packs rows x k values of a (with the given row stride) for the kernel.
func packRows(out, a []float32, stride, count, from, to int) {
	for i := range rows {
		if i >= count {
			for p := range to - from {
				out[p*rows+i] = 0
			}
			continue
		}
		for p, v := range a[i*stride+from : i*stride+to] {
			out[p*rows+i] = v
		}
	}
}

// mul returns a (m x k) times b in a new slice.
func (b *matrix) mul(a []float32, m int) []float32 {
	c := make([]float32, m*b.n)
	if m < rows { // the kernel would mostly multiply zeros
		for i := range m {
			for p, factor := range a[i*b.k : (i+1)*b.k] {
				addScaled(c[i*b.n:(i+1)*b.n], b.raw[p*b.n:(p+1)*b.n], factor)
			}
		}
		return c
	}
	b.once.Do(b.pack)
	width := ceil(b.n, cols)
	parallel(m, blockRows, func(start, end int) {
		packed := make([]float32, rows*depth)
		var edge [rows * cols]float32
		for from := 0; from < b.k; from += depth {
			to := min(from+depth, b.k)
			for i := start; i < end; i += rows {
				count := min(rows, end-i)
				packRows(packed, a[i*b.k:], b.k, count, from, to)
				for j := 0; j < b.n; j += cols {
					panel := b.data[from*width+j*(to-from):]
					if count == rows && j+cols <= b.n {
						kernel(to-from, &packed[0], &panel[0], &c[i*b.n+j], b.n)
						continue
					}
					edge = [rows * cols]float32{}
					kernel(to-from, &packed[0], &panel[0], &edge[0], cols)
					for r := range count {
						out := c[(i+r)*b.n+j:]
						for q := range min(cols, b.n-j) {
							out[q] += edge[r*cols+q]
						}
					}
				}
			}
		}
	})
	return c
}
