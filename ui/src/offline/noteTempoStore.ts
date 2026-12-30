import type { Tempo } from "@/src/player/practice/tempo";
import { getOfflineDb } from "./offlineDb";

// Metronome tempos live on the server and are mirrored here, so they are there
// offline and a change made offline is not lost. One record per PDF key in the
// "meta" store; `pending` marks a change the server has not confirmed yet.
// The remote calls are injected, which keeps this module testable.

const STORE = "meta";
const PREFIX = "noteTempo:";

export type FetchTempo = (key: string) => Promise<Tempo | undefined>;
export type PutTempo = (key: string, tempo: Tempo) => Promise<void>;

interface TempoRecord extends Tempo { key: string; pending: boolean }

const toTempo = ({ bpm, beatsPerBar }: Tempo): Tempo => ({ bpm, beatsPerBar });

async function read(key: string): Promise<TempoRecord | undefined> {
  return (await (await getOfflineDb()).get(STORE, PREFIX + key)) as TempoRecord | undefined;
}

/** Applies a server answer unless the tempo was changed here in the meantime. */
async function confirm(key: string, tempo: Tempo | undefined, sent?: Tempo): Promise<void> {
  const tx = (await getOfflineDb()).transaction(STORE, "readwrite");
  const current = (await tx.store.get(PREFIX + key)) as TempoRecord | undefined;
  const changed = current?.pending && !(sent && sent.bpm === current.bpm && sent.beatsPerBar === current.beatsPerBar);
  if (!changed) {
    if (tempo) await tx.store.put({ key, ...toTempo(tempo), pending: false } satisfies TempoRecord, PREFIX + key);
    else await tx.store.delete(PREFIX + key);
  }
  await tx.done;
}

/** Unsent local change first, then the server, then the local copy. */
export async function loadTempo(key: string, fetchRemote: FetchTempo): Promise<Tempo | undefined> {
  const local = await read(key).catch(() => undefined);
  if (local?.pending) return toTempo(local);
  try {
    const remote = await fetchRemote(key);
    await confirm(key, remote).catch(() => undefined);
    return remote;
  } catch {
    return local && toTempo(local);
  }
}

/** Remembers a change on this device; flushTempos sends it. */
export async function queueTempo(key: string, tempo: Tempo): Promise<void> {
  await (await getOfflineDb()).put(STORE, { key, ...toTempo(tempo), pending: true } satisfies TempoRecord, PREFIX + key);
}

async function flush(putRemote: PutTempo): Promise<boolean> {
  const range = IDBKeyRange.bound(PREFIX, `${PREFIX}\uffff`);
  const all = (await (await getOfflineDb()).getAll(STORE, range)) as TempoRecord[];
  let complete = true;
  for (const record of all.filter((r) => r.pending)) {
    try {
      await putRemote(record.key, toTempo(record));
    } catch {
      complete = false;
      continue;
    }
    await confirm(record.key, record, record);
  }
  return complete;
}

let running: Promise<unknown> = Promise.resolve();

/**
 * Sends all unsent changes; resolves to false if some are still waiting. Runs
 * never overlap, so an older value cannot overtake a newer one.
 */
export function flushTempos(putRemote: PutTempo): Promise<boolean> {
  const next = running.then(() => flush(putRemote));
  running = next.catch(() => undefined);
  return next;
}
