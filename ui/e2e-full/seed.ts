import type { APIRequestContext } from "@playwright/test";

// Fills the real backend through its public API, so the data has exactly the
// shape production serves — nothing in here is a hand-written response.

const inDays = (days: number, hour = 19, minute = 30) => {
    const at = new Date();
    at.setDate(at.getDate() + days);
    at.setHours(hour, minute, 0, 0);
    return at.toISOString();
};
const dateIn = (days: number) => inDays(days).slice(0, 10);

/** People paste such addresses into every text field; they must not burst the layout. */
const LINK = "https://web.konzertmeister.app/appointment/4235991?utm_source=calendar_subscription_export";

export type Seed = Awaited<ReturnType<typeof seed>>;

export async function seed(request: APIRequestContext) {
    const call = async <T = { id: string }>(method: "post" | "put" | "get", path: string, data?: unknown): Promise<T> => {
        const response = await request[method](`/api/v1${path}`, { data });
        if (!response.ok()) throw new Error(`${method} ${path}: ${response.status()} ${await response.text()}`);
        const text = await response.text();
        return (text.startsWith("{") || text.startsWith("[") ? JSON.parse(text) : text) as T;
    };
    // Unique per run, so repeated runs against one database do not collide.
    const run = Date.now().toString(36);
    await call("put", "/users/");

    const holst = await call("post", "/authors", { name: `Gustav Holst ${run}`, extraInformation: "Komponist" });
    const teike = await call("post", "/authors", { name: `Carl Teike ${run}`, extraInformation: "" });
    const arranger = await call("post", "/authors", { name: `Hans Bearbeiter ${run}`, extraInformation: "" });
    const marches = await call("post", "/elements/folders", { name: `Märsche ${run}`, description: "Mappe 1" });
    const concertFolder = await call("post", "/elements/folders", { name: `Konzertstücke ${run}`, description: "" });
    const inner = await call("post", "/elements/folders", { name: `Suiten ${run}`, description: "", parentId: concertFolder.id });
    const empty = await call("post", "/elements/folders", { name: `Leer ${run}`, description: "" });
    const note = (name: string, authorId: string, parentId: string, arrangerId?: string) =>
        call("post", "/elements/notes", { name: `${name} ${run}`, authorId, parentId, arrangerId, description: "Blasorchester", numberOfPages: 2 });
    const march = await note("Alte Kameraden", teike.id, marches.id, arranger.id);
    const suite = await note("Second Suite in F", holst.id, inner.id);
    const planets = await note("Jupiter", holst.id, concertFolder.id);

    const concert = await call("post", "/concerts", {
        title: `Neujahrskonzert ${run}`, description: "Mit Chor", location: "Glückauf-Halle", hints: "Schwarze Kleidung",
        dueDate: inDays(3), noteIds: [march.id, suite.id],
    });

    // Pieces for deleting; all of them are in a concert.
    const trash = await call("post", "/elements/folders", { name: `Löschen ${run}`, description: "" });
    const doomed = [];
    for (const number of [1, 2, 3]) doomed.push(await note(`Weg ${number}`, teike.id, trash.id));
    await call("post", "/concerts", { title: `Abbau ${run}`, description: "", location: "", hints: "", dueDate: inDays(30), noteIds: doomed.map(({ id }) => id) });

    const club = await call("post", "/clubs", {
        name: `Musikverein ${run}`, club_type: "musikverein", street: "Hauptstraße", house_number: "7", location: "Bous",
        postal_code: "66359", country: "DE", confirmed_representative: true, dates_visible_for_all_members: true,
        members_can_send_messages: true, feedback_visibility: "all-members", reason_visibility: "all-members",
    });
    const c = `/clubs/${club.id}`;
    const section = await call("post", `${c}/sections`, { name: "Klarinetten" });
    await call("put", `${c}/sections/${section.id}/min-lineup`, { minLineup: 2 });
    const event = (summary: string, eventType: string, from: string, to?: string) =>
        call("post", `${c}/events`, { summary: `${summary} ${run}`, eventType, startDate: from, endDate: to, location: "Vereinsheim", description: `Bitte pünktlich ${LINK}` });
    const rehearsal = await event("Generalprobe", "REHEARSAL", inDays(2), inDays(2, 21));
    const show = await event("Festkonzert", "CONCERT", inDays(5), inDays(5, 22));
    const weekend = await event("Probenwochenende", "OTHER", inDays(12, 9), inDays(14, 16));
    const nextYear = { ...(await event("Jahreskonzert", "CONCERT", inDays(400))), startYear: inDays(400).slice(0, 4) };
    await call("put", `${c}/events/${rehearsal.id}/program`, {
        entries: [{ title: "Einspielen", durationMinutes: 10 }, { title: `Second Suite in F ${run}`, noteId: suite.id, durationMinutes: 11 }],
    });
    await call("post", `${c}/events/${rehearsal.id}/rehearsal-hints`, { title: "Second Suite in F", barFrom: 41, barTo: 56, text: "Achtel leicht und kurz" });
    await call("post", `${c}/pinboard`, { title: `Uniformen mitbringen ${run}`, body: `Am Freitag ${LINK}`, pinned: true });
    await call("post", `${c}/scores`, { title: `Florentiner Marsch ${run}`, composer: "Julius Fučík", arranger: "" });
    await call("post", `${c}/polls`, { question: `Grillfest? ${run}`, options: ["Ja", "Nein"], multipleChoice: false });
    await call("post", `${c}/equipment`, { kind: "INSTRUMENT", name: `Tuba ${run}`, inventoryNumber: run, manufacturer: "Miraphone" });
    await call("post", `${c}/absences`, { startDate: dateIn(20), endDate: dateIn(27), reason: "Urlaub" });

    return { run, holst, teike, arranger, marches, concertFolder, inner, empty, march, suite, planets, concert, club, section, rehearsal, show, weekend, nextYear };
}
