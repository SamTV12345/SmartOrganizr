import { getOfflineDb } from "./offlineDb";

// What a player keeps for a sheet lives on the server, so that every device shows the same.
// It is mirrored here: it is there offline, and a change made offline is not lost. One
// record per sheet in the "meta" store; `pending` marks a change the server has not
// confirmed yet. The remote calls are injected, which keeps this module testable.

const STORE = "meta";

export type FetchSetting<T> = (key: string) => Promise<T | undefined>;
export type PutSetting<T> = (key: string, value: T) => Promise<void>;

type Stored<T> = T & { key: string; pending: boolean };

const valueOf = <T extends object>({ key: _key, pending: _pending, ...value }: Stored<T>): T => value as unknown as T;

const isSame = <T extends object>(a: T, b: T) => (Object.keys(a) as (keyof T)[]).every((field) => a[field] === b[field]);

export const sheetSettings = <T extends object>(prefix: string) => {
  const read = async (key: string) => (await (await getOfflineDb()).get(STORE, prefix + key)) as Stored<T> | undefined;

  /** Applies a server answer unless the setting was changed here in the meantime. */
  const confirm = async (key: string, value: T | undefined, sent?: T): Promise<void> => {
    const tx = (await getOfflineDb()).transaction(STORE, "readwrite");
    const current = (await tx.store.get(prefix + key)) as Stored<T> | undefined;
    const changed = current?.pending && !(sent && isSame(sent, valueOf(current)));
    if (!changed) {
      if (value) await tx.store.put({ ...value, key, pending: false }, prefix + key);
      else await tx.store.delete(prefix + key);
    }
    await tx.done;
  };

  const flushOnce = async (putRemote: PutSetting<T>): Promise<boolean> => {
    const all = (await (await getOfflineDb()).getAll(STORE, IDBKeyRange.bound(prefix, `${prefix}\uffff`))) as Stored<T>[];
    let complete = true;
    for (const record of all.filter((r) => r.pending)) {
      const value = valueOf(record);
      try {
        await putRemote(record.key, value);
      } catch {
        complete = false;
        continue;
      }
      await confirm(record.key, value, value);
    }
    return complete;
  };
  let running: Promise<unknown> = Promise.resolve();

  return {
    /** Unsent local change first, then the server, then the local copy. */
    load: async (key: string, fetchRemote: FetchSetting<T>): Promise<T | undefined> => {
      const local = await read(key).catch(() => undefined);
      if (local?.pending) return valueOf(local);
      try {
        const remote = await fetchRemote(key);
        await confirm(key, remote).catch(() => undefined);
        return remote;
      } catch {
        return local && valueOf(local);
      }
    },

    /** Remembers a change on this device; flush sends it. */
    queue: async (key: string, value: T): Promise<void> => {
      await (await getOfflineDb()).put(STORE, { ...value, key, pending: true }, prefix + key);
    },

    /**
     * Sends all unsent changes; resolves to false if some are still waiting. Runs
     * never overlap, so an older value cannot overtake a newer one.
     */
    flush: (putRemote: PutSetting<T>): Promise<boolean> => {
      const next = running.then(() => flushOnce(putRemote));
      running = next.catch(() => undefined);
      return next;
    },
  };
};
