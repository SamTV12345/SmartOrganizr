import { useEffect, useState } from "react"
import { detectPitch, windowSize } from "./pitchDetection"
import { median } from "./tuning"

const INTERVAL_MS = 80
/** Median over this many readings; the last tone stays visible through short gaps. */
const SMOOTHING = 5
const HOLD_MS = 1200

export type TunerState =
    | { status: "starting" }
    | { status: "listening"; hz: number | null }
    | { status: "denied" | "noMicrophone" | "failed" }

const failure = (error: unknown): TunerState => {
    const name = error instanceof Error || error instanceof DOMException ? error.name : ""
    if (name === "NotAllowedError" || name === "SecurityError") return { status: "denied" }
    if (name === "NotFoundError" || name === "OverconstrainedError") return { status: "noMicrophone" }
    return { status: "failed" }
}

/**
 * Listens to the microphone while mounted. The audio only goes into an analyser
 * in this browser: it is neither played, recorded nor sent. Changing `attempt`
 * tries again.
 */
export const useTuner = (attempt: number): TunerState => {
    const [state, setState] = useState<TunerState>({ status: "starting" })

    useEffect(() => {
        let closed = false
        let stream: MediaStream | undefined
        let ctx: AudioContext | undefined
        let timer = 0
        const release = () => {
            closed = true
            window.clearInterval(timer)
            stream?.getTracks().forEach((track) => track.stop())
            if (ctx && ctx.state !== "closed") void ctx.close().catch(() => undefined)
        }

        const listen = async () => {
            // Missing without https and in some embedded browsers.
            if (!navigator.mediaDevices?.getUserMedia) return setState({ status: "noMicrophone" })
            // Voice processing would bend and cut sustained tones.
            const granted = await navigator.mediaDevices.getUserMedia({
                audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false },
            })
            stream = granted
            // Closed while the permission prompt was still open.
            if (closed) return granted.getTracks().forEach((track) => track.stop())
            const context = (ctx = new AudioContext())
            const analyser = context.createAnalyser()
            analyser.fftSize = windowSize(context.sampleRate)
            context.createMediaStreamSource(granted).connect(analyser)
            granted.getTracks().forEach((track) => {
                track.onended = () => {
                    release()
                    setState({ status: "failed" })
                }
            })
            setState({ status: "listening", hz: null })

            const samples = new Float32Array(analyser.fftSize)
            let readings: number[] = []
            let lastHeard = 0
            timer = window.setInterval(() => {
                if (context.state !== "running") {
                    void context.resume().catch(() => undefined)
                    return
                }
                analyser.getFloatTimeDomainData(samples)
                const hz = detectPitch(samples, context.sampleRate)
                const now = performance.now()
                if (hz !== null) {
                    lastHeard = now
                    readings = [...readings, hz].slice(-SMOOTHING)
                    setState({ status: "listening", hz: median(readings) })
                } else if (readings.length > 0 && now - lastHeard > HOLD_MS) {
                    readings = []
                    setState({ status: "listening", hz: null })
                }
            }, INTERVAL_MS)
        }

        setState({ status: "starting" })
        listen().catch((error) => {
            if (closed) return
            release()
            setState(failure(error))
        })
        return release
    }, [attempt])

    return state
}
