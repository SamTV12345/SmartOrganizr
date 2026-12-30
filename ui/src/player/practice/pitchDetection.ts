// Pitch detection after McLeod & Wyvill ("A smarter way to find pitch"): the
// normalised square difference is 1 where the signal repeats itself. The first
// peak that is nearly as high as the highest one is the period.

const MIN_HZ = 26
const MAX_HZ = 4300
/** Peaks this close to the highest one count; higher values risk picking a subharmonic. */
const PEAK_RATIO = 0.95
/** Below this the signal is noise rather than a tone. */
const MIN_CLARITY = 0.85
/** Quieter input is treated as silence. */
const MIN_RMS = 0.002

/** Samples needed for a reliable result: about 170 ms, a power of two. */
export const windowSize = (sampleRate: number) => 2 ** Math.round(Math.log2(sampleRate * 0.17))

/** In-place radix-2 FFT. */
const fft = (re: Float64Array, im: Float64Array) => {
    const n = re.length
    for (let i = 1, j = 0; i < n; i++) {
        let bit = n >> 1
        for (; j & bit; bit >>= 1) j ^= bit
        j ^= bit
        if (i < j) {
            ;[re[i], re[j]] = [re[j], re[i]]
            ;[im[i], im[j]] = [im[j], im[i]]
        }
    }
    for (let size = 2; size <= n; size *= 2) {
        const half = size / 2
        for (let k = 0; k < half; k++) {
            const cos = Math.cos((-2 * Math.PI * k) / size)
            const sin = Math.sin((-2 * Math.PI * k) / size)
            for (let a = k; a < n; a += size) {
                const b = a + half
                const r = re[b] * cos - im[b] * sin
                const i = re[b] * sin + im[b] * cos
                re[b] = re[a] - r
                im[b] = im[a] - i
                re[a] += r
                im[a] += i
            }
        }
    }
}

/**
 * Normalised square difference (-1..1) for lags 0..maxLag, `oversample` values
 * per sample: a high note's period is too few samples to find its peak otherwise.
 */
const similarity = (x: Float64Array, maxLag: number, oversample: number): Float64Array => {
    const n = x.length
    // Twice the length, so the autocorrelation does not wrap around.
    const size = n * 2
    const re = new Float64Array(size)
    const im = new Float64Array(size)
    re.set(x)
    fft(re, im)
    // The power spectrum, padded with zeros in the middle, transforms back to the
    // band-limited interpolation of the autocorrelation.
    const power = new Float64Array(size * oversample)
    for (let i = 0; i < n; i++) {
        power[i] = re[i] * re[i] + im[i] * im[i]
        if (i > 0) power[power.length - i] = power[i]
    }
    fft(power, new Float64Array(power.length))
    const out = new Float64Array(maxLag * oversample + 1)
    let energy = 0
    for (let i = 0; i < n; i++) energy += 2 * x[i] * x[i]
    for (let lag = 0; lag <= maxLag; lag++) {
        const next = energy - x[lag] * x[lag] - x[n - 1 - lag] * x[n - 1 - lag]
        for (let part = 0; part < oversample; part++) {
            const i = lag * oversample + part
            const total = energy + ((next - energy) * part) / oversample
            if (i < out.length) out[i] = total > 0 ? (2 * power[i]) / size / total : 0
        }
        energy = next
    }
    return out
}

/** Vertex of the parabola through three points around a local maximum. */
const vertex = (values: Float64Array, at: number, step: number) => {
    const [left, mid, right] = [values[at - step], values[at], values[at + step]]
    const curve = left - 2 * mid + right
    const shift = curve < 0 ? (left - right) / (2 * curve) : 0
    return { lag: at + shift * step, value: mid - ((left - right) * shift) / 4 }
}

const localMaximum = (values: Float64Array, from: number, to: number) => {
    let best = from
    for (let i = from + 1; i <= to; i++) if (values[i] > values[best]) best = i
    return best
}

/** Frequency in Hz of the tone in `samples`, or null for silence and noise. */
export const detectPitch = (samples: Float32Array, sampleRate: number): number | null => {
    const n = samples.length
    const mean = samples.reduce((sum, v) => sum + v, 0) / n
    const x = Float64Array.from(samples, (v) => v - mean)
    const rms = Math.sqrt(x.reduce((sum, v) => sum + v * v, 0) / n)
    if (rms < MIN_RMS) return null

    // From here on lags are counted in fractions of a sample.
    const oversample = sampleRate > 50000 ? 2 : 4
    const rate = sampleRate * oversample
    const nsdf = similarity(x, Math.min(n >> 1, Math.ceil(sampleRate / MIN_HZ) + 1), oversample)
    const maxLag = nsdf.length - 1
    const minLag = Math.floor(rate / MAX_HZ)

    // One peak per positive section, leaving out the one around lag 0.
    const peaks: { at: number; value: number }[] = []
    let lag = 1
    while (lag < maxLag && nsdf[lag] > 0) lag++
    while (lag < maxLag) {
        while (lag < maxLag && nsdf[lag] <= 0) lag++
        const from = lag
        while (lag < maxLag && nsdf[lag] > 0) lag++
        const at = localMaximum(nsdf, from, Math.min(lag, maxLag - 1))
        if (at >= minLag && nsdf[at] > nsdf[at - 1] && nsdf[at] >= nsdf[at + 1]) {
            peaks.push({ at, value: vertex(nsdf, at, 1).value })
        }
    }
    const highest = Math.max(...peaks.map((p) => p.value))
    if (!(highest >= MIN_CLARITY)) return null
    const first = peaks.find((p) => p.value >= highest * PEAK_RATIO)!

    // Measuring over several periods divides the error by their number.
    const step = Math.max(1, Math.round(first.at / 32))
    let period = vertex(nsdf, first.at, step).lag
    for (let count = 2; (count + 0.5) * period < Math.min(maxLag, (n * oversample) / 4); count *= 2) {
        const expected = count * period
        const reach = Math.max(1, Math.floor(period / 4))
        const at = localMaximum(nsdf, Math.round(expected) - reach, Math.round(expected) + reach)
        const { lag: found, value } = vertex(nsdf, at, step)
        if (value < highest * PEAK_RATIO) break
        period = found / count
    }
    return rate / period
}
