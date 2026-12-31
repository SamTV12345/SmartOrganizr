import { describe, expect, it } from "vitest"
import type { TextLine } from "./readText"
import { readTitlePage } from "./titlePage"

const line = (text: string, y: number, height = 0.017, x = 0.7, width = 0.2): TextLine => ({ text, confidence: 0.98, x, y, width, height })

describe("title page of a piece", () => {
    it("tells title, composer and arranger apart", () => {
        const page = readTitlePage([
            line("2. Klarinette in B", 0.08, 0.018, 0.07), line("Böhmischer Traum", 0.1, 0.03, 0.25, 0.5), line("Polka", 0.14, 0.021, 0.45, 0.1),
            line("Norbert Gälle", 0.15), line("arr. Siegfried Rundel", 0.17),
        ])
        expect(page).toEqual({ title: "Böhmischer Traum", composer: "Norbert Gälle", arranger: "Siegfried Rundel", notes: ["2. Klarinette in B", "Polka"] })
    })

    it.each([
        ["Bearb.: Hans Müller", "Hans Müller"], ["Arr.: Siegfried Rundel", "Siegfried Rundel"], ["arranged by John Higgins", "John Higgins"],
        ["Satz: Friedrich Deisenroth", "Friedrich Deisenroth"], ["Bearbeitung: Ernst Mosch", "Ernst Mosch"], ["Arrangement von Franz Watz", "Franz Watz"],
        ["(arr. Siegfried Rundel)", "Siegfried Rundel"], ["Arrangeur: Kees Vlak", "Kees Vlak"], ["Arranger: John Higgins", "John Higgins"], ["ARR. FRANZ WATZ", "FRANZ WATZ"],
        ["Arr.Siegfried Rundel", "Siegfried Rundel"], ["Instrumentierung: Alexander Pfluger", "Alexander Pfluger"], ["Blasorchesterfassung: Hans Müller", "Hans Müller"],
        ["bearbeitet für Blasorchester von Hans Müller", "Hans Müller"],
    ])("reads the arranger from %s", (text, arranger) => {
        expect(readTitlePage([line("Titel des Stücks", 0.1, 0.03), line(text, 0.2)])).toMatchObject({ arranger, composer: "", notes: [] })
    })

    it.each([
        ["Musik: Peter Schad", "Peter Schad"], ["Music by Elton John", "Elton John"], ["Carl Teike (1864–1922)", "Carl Teike"],
        ["Cuno Graf von Moltke", "Cuno Graf von Moltke"], ["Antonín Žváček", "Antonín Žváček"], ["J. Fučík", "J. Fučík"],
    ])("reads the composer from %s", (text, composer) => {
        expect(readTitlePage([line("Titel des Stücks", 0.1, 0.03), line(text, 0.2)]).composer).toBe(composer)
    })

    it("splits a line with both names", () => {
        expect(readTitlePage([line("Alte Kameraden", 0.1, 0.03), line("Carl Teike / arr. Hans Müller", 0.2)])).toMatchObject({ title: "Alte Kameraden", composer: "Carl Teike", arranger: "Hans Müller" })
    })

    it("reads a name below its label, and one person who did both", () => {
        expect(readTitlePage([line("Titel des Stücks", 0.1, 0.03), line("Arrangement:", 0.2), line("Siegfried Rundel", 0.22)])).toMatchObject({ arranger: "Siegfried Rundel", composer: "" })
        expect(readTitlePage([line("Titel des Stücks", 0.1, 0.03), line("Musik und Arrangement: Peter Schad", 0.2)])).toMatchObject({ arranger: "Peter Schad", composer: "Peter Schad", notes: [] })
        expect(readTitlePage([line("Titel des Stücks", 0.1, 0.03), line("Norbert Gälle Arrangement: Hans Müller", 0.2)])).toMatchObject({ arranger: "Hans Müller", composer: "Norbert Gälle" })
    })

    it("joins a title of two lines", () => {
        expect(readTitlePage([line("Des Großen Kurfürsten", 0.1, 0.03), line("Reitermarsch", 0.14, 0.029), line("AM II, 72", 0.19)]).title).toBe("Des Großen Kurfürsten Reitermarsch")
    })

    it("does not make a composer of a subtitle, an imprint or a part", () => {
        const page = readTitlePage([line("Der König der Löwen", 0.1, 0.03), line("Grande Marcia Italiana", 0.15, 0.02, 0.3, 0.3), line("Alto Saxophone", 0.05), line("© Musikverlag Rundel GmbH", 0.4), line("Tempo di Marcia", 0.6)])
        expect(page).toEqual({ title: "Der König der Löwen", composer: "", arranger: "", notes: ["Grande Marcia Italiana", "Alto Saxophone"] })
    })

    it("does not take what stands between the notes for the title", () => {
        const page = readTitlePage([
            line("FLUTE 1, 2", 0.05, 0.014, 0.06), line("MAN IN THE ICE", 0.06, 0.02, 0.33, 0.34), line("OTTO M. SCHWARZ", 0.085, 0.012), line("Dramatically", 0.12, 0.013, 0.08),
            line("pPp Play only if no synthesizer", 0.2, 0.014, 0.12), line("12 Play Solo", 0.27, 0.03, 0.4),
        ])
        expect(page).toEqual({ title: "MAN IN THE ICE", composer: "OTTO M. SCHWARZ", arranger: "", notes: ["FLUTE 1, 2", "Dramatically"] })
    })

    it("does not take a large line further down for the title", () => {
        const page = readTitlePage([line("MAN IN THE ICE", 0.06, 0.02, 0.33, 0.34), line("Mysterious Theme", 0.3, 0.03, 0.3, 0.3)])
        expect(page).toMatchObject({ title: "MAN IN THE ICE", notes: [] })
    })

    it.each(["Tutti Frutti", "Solo für Anna", "Play That Funky Music", "Coda di Volpe", "Fine Time"])("keeps %s as a title", (title) => {
        expect(readTitlePage([line(title, 0.1, 0.03, 0.3, 0.4), line("Hans Müller", 0.15)]).title).toBe(title)
    })

    it("copes with nothing", () => {
        expect(readTitlePage([])).toEqual({ title: "", composer: "", arranger: "", notes: [] })
    })
})
