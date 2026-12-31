import { describe, expect, it } from "vitest";
import { apiFetch } from "./client";

const get = (response: Response) =>
    apiFetch.GET("/v1/authors", { baseUrl: "http://localhost", fetch: async () => response } as never);

describe("api client errors", () => {
    it.each([undefined, { "Content-Length": "0" }])("treats an error without a body as an error (%o)", async (headers) => {
        const { error, response } = await get(new Response(null, { status: 502, headers: headers as HeadersInit }));
        expect(error).toBe("Request failed with status 502");
        expect(response.status).toBe(502);
    });

    it("leaves error bodies and successful answers alone", async () => {
        expect((await get(new Response(JSON.stringify({ error: "nope" }), { status: 400 }))).error).toEqual({ error: "nope" });
        expect((await get(new Response(null, { status: 204 }))).error).toBeUndefined();
    });
});
