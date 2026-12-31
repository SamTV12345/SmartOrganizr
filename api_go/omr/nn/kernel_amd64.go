package nn

import (
	"unsafe"

	"golang.org/x/sys/cpu"
)

//go:noescape
func kernelAVX2(k int, a, b, c *float32, stride int)

//go:noescape
func addScaledAVX2(out, in *float32, n int, factor float32)

var hasAVX2 = cpu.X86.HasAVX2 && cpu.X86.HasFMA

// Slow tells that the CPU lacks the instructions that make the networks ten times faster.
func Slow() bool { return !hasAVX2 }

func kernel(k int, a, b, c *float32, stride int) {
	if hasAVX2 {
		kernelAVX2(k, a, b, c, stride)
		return
	}
	kernelGo(k, (*[1 << 28]float32)(unsafe.Pointer(a)), (*[1 << 28]float32)(unsafe.Pointer(b)), (*[1 << 28]float32)(unsafe.Pointer(c)), stride)
}

// addScaled adds in times factor to out.
func addScaled(out, in []float32, factor float32) {
	done := 0
	if hasAVX2 && len(in) >= 8 {
		done = len(in) &^ 7
		addScaledAVX2(&out[0], &in[0], done, factor)
	}
	for i := done; i < len(in); i++ {
		out[i] += factor * in[i]
	}
}
