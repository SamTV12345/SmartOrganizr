import { beforeEach, describe, expect, it } from "vitest";
import { clearOfflineData } from "./offlineDb";
import { flushTempos, loadTempo, queueTempo } from "./noteTempoStore";
import type { Tempo } from "@/src/player/practice/tempo";

const offline = async () => { throw new Error("offline"); };
const slow: Tempo = { bpm: 60, beatsPerBar: 3 };
const fast: Tempo = { bpm: 144, beatsPerBar: 4 };

describe("noteTempoStore", () => {
  beforeEach(async () => { await clearOfflineData(); });

  it("loads from the server and keeps a copy for offline use", async () => {
    expect(await loadTempo("n1", offline)).toBeUndefined();
    expect(await loadTempo("n1", async () => slow)).toEqual(slow);
    expect(await loadTempo("n1", offline)).toEqual(slow);
    expect(await loadTempo("n2", offline)).toBeUndefined();
  });

  it("a change made offline wins until it is sent", async () => {
    await queueTempo("n1", fast);
    expect(await flushTempos(offline)).toBe(false);
    expect(await loadTempo("n1", async () => slow)).toEqual(fast);

    const sent: unknown[] = [];
    expect(await flushTempos(async (key, tempo) => { sent.push([key, tempo]); })).toBe(true);
    expect(sent).toEqual([["n1", fast]]);
    expect(await flushTempos(async () => { throw new Error("nothing left to send"); })).toBe(true);
    expect(await loadTempo("n1", async () => slow)).toEqual(slow);
  });

  it("one failing piece does not hold up the others", async () => {
    await queueTempo("a", slow);
    await queueTempo("b", fast);
    const sent: string[] = [];
    expect(await flushTempos(async (key) => { if (key === "a") throw new Error("rejected"); sent.push(key); })).toBe(false);
    expect(sent).toEqual(["b"]);
  });

  it("keeps a change made while an older one is being sent, and sends it last", async () => {
    await queueTempo("n1", slow);
    const sent: number[] = [];
    const first = flushTempos(async (_, tempo) => { await queueTempo("n1", fast); sent.push(tempo.bpm); });
    const second = flushTempos(async (_, tempo) => { sent.push(tempo.bpm); });
    await Promise.all([first, second]);
    expect(sent).toEqual([60, 144]);
    expect(await loadTempo("n1", offline)).toEqual(fast);
  });
});
