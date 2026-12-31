import { getOfflineDb } from "./offlineDb";

// The notes read from photos (MusicXML), mirrored for use without network. One record
// per piece in the "meta" store. The remote call is injected, which keeps this testable.

const STORE = "meta";
const PREFIX = "score:";

export type FetchScore = (noteId: string) => Promise<string | undefined>;

/** Server first; the copy on this device when it cannot be reached. */
export async function loadScore(noteId: string, fetchRemote: FetchScore): Promise<string | undefined> {
  let score: string | undefined;
  try {
    score = await fetchRemote(noteId);
  } catch {
    return (await (await getOfflineDb()).get(STORE, PREFIX + noteId)) as string | undefined;
  }
  try {
    const db = await getOfflineDb();
    if (score) await db.put(STORE, score, PREFIX + noteId);
    else await db.delete(STORE, PREFIX + noteId);
  } catch {
    // Without a local copy it still works online.
  }
  return score;
}
