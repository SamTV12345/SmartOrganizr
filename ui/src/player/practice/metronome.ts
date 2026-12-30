import { BeatScheduler, type Beat } from "./beatScheduler"
import { DEFAULT_TEMPO, type Tempo } from "./tempo"

/** How far ahead clicks are handed to Web Audio, and how often we look. */
const LOOKAHEAD_S = 0.15
const WAKE_MS = 25

/**
 * Metronome on the Web Audio clock. The interval only wakes the scheduler up;
 * the clicks themselves are started sample-accurately ahead of time.
 */
export class Metronome {
    private ctx: AudioContext | undefined
    private bus: GainNode | undefined
    private scheduler: BeatScheduler | undefined
    private timer = 0
    private frame = 0
    private queue: Beat[] = []
    private tempo = DEFAULT_TEMPO
    private muted = false
    private beat: number | null = null
    private listeners = new Set<() => void>()

    subscribe = (listener: () => void) => {
        this.listeners.add(listener)
        return () => {
            this.listeners.delete(listener)
        }
    }

    /** Beat sounding right now, null when stopped. */
    getBeat = () => this.beat

    private setBeat(beat: number | null) {
        this.beat = beat
        this.listeners.forEach((listener) => listener())
    }

    /** Must be called from a user gesture. Throws when Web Audio is unavailable. */
    start() {
        this.stop()
        const ctx = (this.ctx ??= new AudioContext())
        this.bus = ctx.createGain()
        this.bus.gain.value = this.muted ? 0 : 1
        this.bus.connect(ctx.destination)
        this.scheduler = new BeatScheduler(this.tempo, ctx.currentTime + 0.08)
        this.timer = window.setInterval(this.wake, WAKE_MS)
        this.wake()
        this.frame = requestAnimationFrame(this.draw)
    }

    stop() {
        window.clearInterval(this.timer)
        cancelAnimationFrame(this.frame)
        // Also silences clicks that are already scheduled.
        this.bus?.disconnect()
        this.bus = undefined
        this.scheduler = undefined
        this.queue = []
        this.setBeat(null)
    }

    /** Stops and gives the audio device back; start() works again afterwards. */
    dispose() {
        this.stop()
        void this.ctx?.close().catch(() => undefined)
        this.ctx = undefined
    }

    setTempo(tempo: Tempo) {
        this.tempo = tempo
        if (this.ctx) this.scheduler?.setTempo(tempo, this.ctx.currentTime)
    }

    setMuted(muted: boolean) {
        this.muted = muted
        if (this.bus) this.bus.gain.value = muted ? 0 : 1
    }

    private wake = () => {
        const { ctx, bus, scheduler } = this
        if (!ctx || !bus || !scheduler) return
        // Phone calls or a sleeping tablet suspend the context.
        if (ctx.state !== "running") void ctx.resume().catch(() => undefined)
        for (const beat of scheduler.take(ctx.currentTime, LOOKAHEAD_S)) {
            this.click(ctx, bus, beat)
            this.queue.push(beat)
        }
    }

    private click(ctx: AudioContext, bus: GainNode, { time, index }: Beat) {
        const osc = ctx.createOscillator()
        const gain = ctx.createGain()
        osc.frequency.value = index === 0 ? 1600 : 1000
        gain.gain.setValueAtTime(index === 0 ? 1 : 0.6, time)
        gain.gain.exponentialRampToValueAtTime(0.001, time + 0.05)
        osc.connect(gain).connect(bus)
        osc.start(time)
        osc.stop(time + 0.06)
    }

    /** Shows a beat when it is heard, not when it is scheduled. */
    private draw = () => {
        if (!this.ctx) return
        const heard = this.ctx.currentTime - (this.ctx.outputLatency || 0)
        let current: Beat | undefined
        while (this.queue.length > 0 && this.queue[0].time <= heard) current = this.queue.shift()
        if (current) this.setBeat(current.index)
        this.frame = requestAnimationFrame(this.draw)
    }
}
