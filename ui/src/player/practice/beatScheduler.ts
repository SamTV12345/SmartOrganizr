import type { Tempo } from "./tempo"

export interface Beat {
    /** Audio clock time in seconds. */
    time: number
    /** 0 is the accented first beat of the bar. */
    index: number
}

/** Beats later than this are skipped instead of being played too late. */
const MAX_LATE = 0.02

/**
 * Decides which beats are due. All times come from the audio clock: each beat is
 * placed relative to the previous one, so a late caller never shifts the pulse.
 */
export class BeatScheduler {
    private lastTime = -Infinity
    private nextTime: number
    private nextIndex = 0

    constructor(
        private tempo: Tempo,
        startTime: number,
    ) {
        this.nextTime = startTime
    }

    private get interval() {
        return 60 / this.tempo.bpm
    }

    /** Takes effect with the next beat that has not been handed out yet. */
    setTempo(tempo: Tempo, now: number) {
        if (tempo.bpm !== this.tempo.bpm && this.lastTime > -Infinity) {
            this.nextTime = Math.max(this.lastTime + 60 / tempo.bpm, now)
        }
        this.tempo = tempo
        if (this.nextIndex >= tempo.beatsPerBar) this.nextIndex = 0
    }

    /** Beats up to `horizon` seconds ahead of `now` that were not returned before. */
    take(now: number, horizon: number): Beat[] {
        const beats: Beat[] = []
        while (this.nextTime < now + horizon) {
            if (this.nextTime >= now - MAX_LATE) beats.push({ time: Math.max(now, this.nextTime), index: this.nextIndex })
            this.lastTime = this.nextTime
            this.nextTime += this.interval
            this.nextIndex = (this.nextIndex + 1) % this.tempo.beatsPerBar
        }
        return beats
    }
}
