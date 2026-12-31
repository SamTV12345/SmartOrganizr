import { beforeEach, describe, expect, it } from "vitest";
import { clearOfflineData } from "./offlineDb";
import { loadScore } from "./scoreStore";

const offline = async () => { throw new Error("offline"); };

describe("scoreStore", () => {
  beforeEach(async () => { await clearOfflineData(); });

  it("keeps the notes for use without network", async () => {
    expect(await loadScore("n1", offline)).toBeUndefined();
    expect(await loadScore("n1", async () => "<score/>")).toBe("<score/>");
    expect(await loadScore("n1", offline)).toBe("<score/>");
    expect(await loadScore("n2", offline)).toBeUndefined();
  });

  it("forgets notes that were removed on the server", async () => {
    await loadScore("n1", async () => "<score/>");
    await loadScore("n1", async () => undefined);
    expect(await loadScore("n1", offline)).toBeUndefined();
  });
});
