import type { Performance, Sound } from "./playback"

/** How far ahead notes are handed to Web Audio, and how often we look. */
const LOOKAHEAD_S = 0.2
const WAKE_MS = 40
const START_DELAY_S = 0.1

/** A soft reed or brass sound: some overtones, falling off. */
const OVERTONES = [0, 1, 0.55, 0.38, 0.2, 0.12, 0.07, 0.04]

export type PlayerState =
    | { status: "stopped" }
    | { status: "countIn" }
    /** `mark` is the position in the marks of the performance. */
    | { status: "playing"; mark: number }

export interface PlayOptions {
    bpm: number
    countIn: boolean
    loop: boolean
}

/** Position in the music (parts of a whole note) for a moment of the audio clock, and back. */
export class PlayClock {
    private time: number
    private position: number
    private speed: number

    constructor(time: number, position: number, beat: number, bpm: number) {
        this.time = time
        this.position = position
        this.speed = (beat * bpm) / 60
    }

    positionAt = (time: number) => this.position + (time - this.time) * this.speed
    timeAt = (position: number) => this.time + (position - this.position) / this.speed
    seconds = (length: number) => length / this.speed

    /** Goes on from here at another speed. */
    changeTempo(now: number, beat: number, bpm: number) {
        this.position = this.positionAt(now)
        this.time = now
        this.speed = (beat * bpm) / 60
    }
}

/** Plays read notes with Web Audio. The interval only hands over notes; the audio clock keeps time. */
export class ScorePlayer {
    private ctx: AudioContext | undefined
    private bus: GainNode | undefined
    private wave: PeriodicWave | undefined
    private clock: PlayClock | undefined
    private performance: Performance | undefined
    private options: PlayOptions = { bpm: 100, countIn: true, loop: false }
    /** Next sound and next click of the count-in; rounds of a loop already handed over. */
    private next = 0
    private click = 0
    private round = 0
    private timer = 0
    private frame = 0
    private state: PlayerState = { status: "stopped" }
    private listeners = new Set<() => void>()

    subscribe = (listener: () => void) => {
        this.listeners.add(listener)
        return () => {
            this.listeners.delete(listener)
        }
    }

    getState = () => this.state

    private setState(state: PlayerState) {
        const same = state.status === this.state.status && (state.status !== "playing" || this.state.status !== "playing" || state.mark === this.state.mark)
        if (same) return
        this.state = state
        this.listeners.forEach((listener) => listener())
    }

    /** Must be called from a user gesture. Throws when Web Audio is unavailable. */
    start(performance: Performance, options: PlayOptions) {
        this.stop()
        const ctx = (this.ctx ??= new AudioContext())
        void ctx.resume().catch(() => undefined)
        this.wave ??= ctx.createPeriodicWave(new Float32Array(OVERTONES.length), new Float32Array(OVERTONES))
        this.bus = ctx.createGain()
        // Several parts at once must not distort.
        this.bus.gain.value = 0.35
        this.bus.connect(ctx.destination)
        this.performance = performance
        this.options = options
        this.next = this.click = this.round = 0
        const lead = options.countIn ? performance.countIn * performance.beat : 0
        this.clock = new PlayClock(ctx.currentTime + START_DELAY_S, -lead, performance.beat, options.bpm)
        this.setState(options.countIn ? { status: "countIn" } : { status: "playing", mark: 0 })
        this.timer = window.setInterval(this.wake, WAKE_MS)
        this.wake()
        this.frame = requestAnimationFrame(this.draw)
    }

    stop() {
        window.clearInterval(this.timer)
        cancelAnimationFrame(this.frame)
        // Also silences notes that are already handed over.
        this.bus?.disconnect()
        this.bus = undefined
        this.performance = undefined
        this.setState({ status: "stopped" })
    }

    dispose() {
        this.stop()
        void this.ctx?.close().catch(() => undefined)
        this.ctx = undefined
        this.wave = undefined
    }

    setTempo(bpm: number) {
        this.options = { ...this.options, bpm }
        if (this.ctx && this.performance) this.clock?.changeTempo(this.ctx.currentTime, this.performance.beat, bpm)
    }

    setLoop(loop: boolean) {
        this.options = { ...this.options, loop }
    }

    private wake = () => {
        const { ctx, bus, clock, performance } = this
        if (!ctx || !bus || !clock || !performance) return
        // Phone calls or a sleeping tablet suspend the context.
        if (ctx.state !== "running") void ctx.resume().catch(() => undefined)
        const until = clock.positionAt(ctx.currentTime + LOOKAHEAD_S)
        if (this.options.countIn) this.scheduleClicks(ctx, bus, clock, performance, until)
        this.scheduleSounds(ctx, bus, clock, performance, until)
    }

    private scheduleClicks(ctx: AudioContext, bus: GainNode, clock: PlayClock, { countIn, beat }: Performance, until: number) {
        for (; this.click < countIn && (this.click - countIn) * beat <= until; this.click++) {
            this.playClick(ctx, bus, clock.timeAt((this.click - countIn) * beat), this.click === 0)
        }
    }

    private scheduleSounds(ctx: AudioContext, bus: GainNode, clock: PlayClock, { sounds, length }: Performance, until: number) {
        if (sounds.length === 0) return
        for (;;) {
            if (this.next >= sounds.length) {
                if (!this.options.loop || (this.round + 1) * length > until) return
                this.next = 0
                this.round++
            }
            const sound = sounds[this.next]
            const position = sound.start + this.round * length
            if (position > until) return
            this.playSound(ctx, bus, sound, clock.timeAt(position), clock.seconds(sound.length))
            this.next++
        }
    }

    private playSound(ctx: AudioContext, bus: GainNode, { midi, volume }: Sound, time: number, seconds: number) {
        const start = Math.max(time, ctx.currentTime)
        const end = start + Math.max(seconds, 0.05)
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.setPeriodicWave(this.wave!)
        osc.frequency.value = 440 * 2 ** ((midi - 69) / 12)
        gain.gain.setValueAtTime(0, start)
        gain.gain.linearRampToValueAtTime(volume, start + 0.02)
        gain.gain.linearRampToValueAtTime(volume * 0.75, Math.max(start + 0.03, end - 0.03))
        gain.gain.linearRampToValueAtTime(0, end)
        osc.connect(gain).connect(bus)
        osc.start(start)
        osc.stop(end + 0.01)
    }

    private playClick(ctx: AudioContext, bus: GainNode, time: number, first: boolean) {
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.frequency.value = first ? 1600 : 1000
        gain.gain.setValueAtTime(1, time)
        gain.gain.exponentialRampToValueAtTime(0.001, time + 0.05)
        osc.connect(gain).connect(bus)
        osc.start(time)
        osc.stop(time + 0.06)
    }

    /** Marks a note when it is heard, not when it is handed over. */
    private draw = () => {
        const { ctx, clock, performance } = this
        if (!ctx || !clock || !performance) return
        const heard = clock.positionAt(ctx.currentTime - (ctx.outputLatency || 0))
        const total = performance.length * (this.options.loop ? Infinity : this.round + 1)
        if (heard >= total || performance.length <= 0) {
            this.stop()
            return
        }
        if (heard >= 0) {
            const position = heard % performance.length
            this.setState({ status: "playing", mark: markAt(performance, position) })
        }
        this.frame = requestAnimationFrame(this.draw)
    }
}

/** The mark that counts at a position: the last one that has begun. */
export const markAt = ({ marks }: Performance, position: number): number => {
    let low = 0
    let high = marks.length - 1
    while (low < high) {
        const middle = Math.ceil((low + high) / 2)
        if (marks[middle].start <= position + 1e-6) low = middle
        else high = middle - 1
    }
    return low
}
