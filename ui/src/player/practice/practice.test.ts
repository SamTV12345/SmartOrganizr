import { describe, expect, it } from "vitest"
import { noteName } from "@/src/instruments/noteNames"
import { BeatScheduler } from "./beatScheduler"
import { detectPitch, windowSize } from "./pitchDetection"
import { addTap, clampBeats, clampBpm, tapBpm } from "./tempo"
import { clampA4, median, toPitch } from "./tuning"

describe("BeatScheduler", () => {
    /** Wakes the scheduler at irregular times, like a busy main thread would. */
    const run = (scheduler: BeatScheduler, from: number, to: number) => {
        const beats = []
        for (let now = from, i = 0; now < to; now += [0.025, 0.04, 0.11, 0.026][i++ % 4]) beats.push(...scheduler.take(now, 0.15))
        return beats
    }

    it("keeps exact time no matter when it is woken up", () => {
        const beats = run(new BeatScheduler({ bpm: 137, beatsPerBar: 4 }, 0.1), 0, 300)
        expect(beats.length).toBeGreaterThan(680)
        beats.forEach((b, i) => {
            expect(b.time).toBeCloseTo(0.1 + (i * 60) / 137, 6)
            expect(b.index).toBe(i % 4)
        })
    })

    it("hands out every beat once and only within the lookahead", () => {
        const s = new BeatScheduler({ bpm: 60, beatsPerBar: 2 }, 0)
        expect(s.take(0, 0.15)).toEqual([{ time: 0, index: 0 }])
        expect(s.take(0.5, 0.15)).toEqual([])
        expect(s.take(0.9, 0.15)).toEqual([{ time: 1, index: 1 }])
        expect(s.take(0.95, 0.15)).toEqual([])
    })

    it("skips beats missed while suspended and stays in phase", () => {
        const s = new BeatScheduler({ bpm: 60, beatsPerBar: 4 }, 0)
        s.take(0, 0.15)
        expect(s.take(5.5, 0.6)).toEqual([{ time: 6, index: 2 }])
    })

    it("changes tempo from the last beat on, never into the past", () => {
        const s = new BeatScheduler({ bpm: 60, beatsPerBar: 4 }, 0)
        s.take(0, 0.1)
        s.setTempo({ bpm: 120, beatsPerBar: 4 }, 0.2)
        expect(s.take(0.45, 0.15)).toEqual([{ time: 0.5, index: 1 }])
        s.setTempo({ bpm: 240, beatsPerBar: 4 }, 0.9)
        expect(s.take(0.9, 0.15)).toEqual([{ time: 0.9, index: 2 }])
    })

    it("changing only the bar keeps the pulse and restarts at one when needed", () => {
        const s = new BeatScheduler({ bpm: 60, beatsPerBar: 4 }, 0)
        s.take(0, 2.5) // beats 0, 1, 2
        s.setTempo({ bpm: 60, beatsPerBar: 3 }, 2.6)
        expect(s.take(2.9, 1.2)).toEqual([{ time: 3, index: 0 }, { time: 4, index: 1 }])
    })

    it("accents every beat in a one-beat bar", () => {
        expect(new BeatScheduler({ bpm: 60, beatsPerBar: 1 }, 0).take(0, 2.5).map((b) => b.index)).toEqual([0, 0, 0])
    })
})

describe("tap tempo", () => {
    const tap = (times: number[]) => tapBpm(times.reduce(addTap, [] as number[]))

    it("needs two taps", () => {
        expect(tap([])).toBeUndefined()
        expect(tap([1000])).toBeUndefined()
        expect(tap([1000, 1500])).toBe(120)
    })
    it("averages uneven taps", () => expect(tap([0, 510, 990, 1505, 2000])).toBe(120))
    it("measures the slowest tempo", () => expect(tap([0, 2000, 4000])).toBe(30))
    it("starts over after a pause", () => expect(tap([0, 500, 1000, 9000, 9600])).toBe(100))
    it("follows the latest taps", () => {
        const times = [0, 1000, 2000]
        for (let i = 1; i <= 6; i++) times.push(2000 + i * 500)
        expect(tap(times)).toBe(120)
    })
    it("stays within the allowed range", () => {
        expect(tap([0, 50, 100])).toBe(250)
        expect([clampBpm(12), clampBpm(99.6), clampBpm(999)]).toEqual([30, 100, 250])
        expect([clampBeats(0), clampBeats(13)]).toEqual([1, 12])
    })
})

describe("pitch detection", () => {
    /** Deterministic noise, so a failure is reproducible. */
    const noise = () => {
        let seed = 42
        return () => ((seed = (seed * 16807) % 2147483647) / 2147483647) * 2 - 1
    }
    const tone = (hz: number, rate: number, partials: number[], noiseLevel = 0) => {
        const random = noise()
        return Float32Array.from({ length: windowSize(rate) }, (_, i) =>
            0.1 * (partials.reduce((sum, amp, p) => {
                const f = hz * (p + 1)
                return f < rate / 2 ? sum + amp * Math.sin((2 * Math.PI * f * i) / rate + p * 1.3) : sum
            }, 0) + noiseLevel * random()),
        )
    }
    const centsOff = (samples: Float32Array, rate: number, hz: number) => {
        const found = detectPitch(samples, rate)
        return found === null ? Infinity : Math.abs(1200 * Math.log2(found / hz))
    }

    const sine = [1]
    const brass = [0.5, 0.9, 1, 0.8, 0.6, 0.45, 0.3, 0.2, 0.15, 0.1]
    const sawtooth = Array.from({ length: 20 }, (_, i) => 1 / (i + 1))
    const clarinet = [1, 0.05, 0.7, 0.05, 0.5, 0.05, 0.3]
    const weakFundamental = [0.2, 1, 0.5, 0.3]
    const missingFundamental = [0, 0.8, 1, 0.6]
    // Tuba A₂ to the top of the piccolo, plus everything in between.
    const pitches = [27.5, 29.14, 36.7, 43.65, 58.27, 82.41, 116.54, 196, 233.08, 311.13, 442, 466.16, 698.46, 987.77, 1318.5, 1760, 2093, 2500, 3520, 4186]

    for (const rate of [44100, 48000, 96000]) {
        for (const [name, partials] of Object.entries({ sine, brass, sawtooth, clarinet, weakFundamental, missingFundamental })) {
            it(`${name} at ${rate} Hz: within 1 cent from 27.5 to 4186 Hz`, () => {
                for (const hz of pitches) expect(centsOff(tone(hz, rate, partials), rate, hz), `${hz} Hz`).toBeLessThan(1)
            })
        }
    }

    it("stays within 3 cents with background noise", () => {
        for (const partials of [sine, brass, sawtooth, clarinet]) {
            for (const hz of pitches) expect(centsOff(tone(hz, 48000, partials, 0.1), 48000, hz), `${hz} Hz`).toBeLessThan(3)
        }
    })

    it("hears detuned notes as detuned", () => {
        for (const cents of [-40, -7, 3, 25]) {
            const hz = 442 * 2 ** (cents / 1200)
            expect(toPitch(detectPitch(tone(hz, 48000, brass), 48000)!, 442).cents).toBeCloseTo(cents, 0)
        }
    })

    it("ignores silence, noise and a constant offset", () => {
        const random = noise()
        expect(detectPitch(new Float32Array(8192), 48000)).toBeNull()
        expect(detectPitch(new Float32Array(8192).fill(0.5), 48000)).toBeNull()
        expect(detectPitch(Float32Array.from({ length: 8192 }, () => random() * 0.3), 48000)).toBeNull()
    })
})

describe("tuning", () => {
    it("measures cents against the chosen concert pitch", () => {
        expect(toPitch(442, 442)).toEqual({ midi: 69, cents: 0 })
        expect(toPitch(442, 440).cents).toBeCloseTo(7.85, 2)
        expect(toPitch(440, 442).cents).toBeCloseTo(-7.85, 2)
        expect(toPitch(415, 440)).toMatchObject({ midi: 68 })
        expect(toPitch(442 * 2 ** (49 / 1200), 442).cents).toBeCloseTo(49, 6)
        expect(toPitch(442 * 2 ** (51 / 1200), 442)).toMatchObject({ midi: 70 })
        expect([clampA4(400), clampA4(500)]).toEqual([415, 466])
    })

    it("names the written note for transposing instruments", () => {
        const written = (hz: number, tr: Parameters<typeof toPitch>[2]) => noteName(toPitch(hz, 440, tr).midi, "de")
        const bFlat3 = 233.08
        expect(written(bFlat3, "concert")).toBe("ais / b")
        expect(written(bFlat3, "bb")).toBe("c¹")
        expect(written(311.13, "eb")).toBe("c²")
        expect(written(349.23, "f")).toBe("c²")
        // Cents do not depend on the transposition.
        expect(toPitch(236, 440, "eb").cents).toBe(toPitch(236, 440).cents)
    })

    it("names even the lowest and highest notes", () => {
        expect(noteName(toPitch(27.5, 440).midi, "de")).toBe("A₂")
        expect(noteName(toPitch(4186, 440, "eb").midi, "de")).toBe("a⁵")
    })

    it("median drops outliers", () => expect(median([60, 60.1, 72, 59.9, 60])).toBe(60))
})
