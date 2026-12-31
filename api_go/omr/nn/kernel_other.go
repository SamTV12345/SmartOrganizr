//go:build !amd64 && !arm64

package nn

import "unsafe"

func kernel(k int, a, b, c *float32, stride int) {
	kernelGo(k, (*[1 << 28]float32)(unsafe.Pointer(a)), (*[1 << 28]float32)(unsafe.Pointer(b)), (*[1 << 28]float32)(unsafe.Pointer(c)), stride)
}

// addScaled adds in times factor to out.
func addScaled(out, in []float32, factor float32) {
	for i, v := range in {
		out[i] += factor * v
	}
}
