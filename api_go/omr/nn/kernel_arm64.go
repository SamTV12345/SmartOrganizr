package nn

//go:noescape
func kernelNEON(k int, a, b, c *float32, stride int)

//go:noescape
func addScaledNEON(out, in *float32, n int, factor float32)

func kernel(k int, a, b, c *float32, stride int) { kernelNEON(k, a, b, c, stride) }

// addScaled adds in times factor to out.
func addScaled(out, in []float32, factor float32) {
	done := len(in) &^ 3
	if done > 0 {
		addScaledNEON(&out[0], &in[0], done, factor)
	}
	for i := done; i < len(in); i++ {
		out[i] += factor * in[i]
	}
}
