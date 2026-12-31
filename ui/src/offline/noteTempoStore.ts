import type { Tempo } from "@/src/player/practice/tempo";
import { type FetchSetting, type PutSetting, sheetSettings } from "./sheetSettings";

export type FetchTempo = FetchSetting<Tempo>;
export type PutTempo = PutSetting<Tempo>;

/** The metronome tempo of each sheet. */
export const { load: loadTempo, queue: queueTempo, flush: flushTempos } = sheetSettings<Tempo>("noteTempo:");
