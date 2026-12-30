import { describe, expect, it } from "vitest"
import {
  buildGemaCsv,
  buildGemaPrintHtml,
  countGaps,
  csvCell,
  gemaFileName,
  type GemaColumns,
  type GemaRow,
} from "./GemaExport"

const columns: GemaColumns = ["Nr.", "Titel", "Komponist", "Bearbeiter", "Dauer (Min.)"]
const row = (patch: Partial<GemaRow> = {}): GemaRow => ({
  position: 1,
  title: "Abel Tasman",
  composer: "Kees Vlak",
  arranger: "",
  duration: "7",
  ...patch,
})

describe("csvCell", () => {
  it("leaves plain text alone", () => {
    expect(csvCell("Frühlingsstimmen, op. 410")).toBe("Frühlingsstimmen, op. 410")
    expect(csvCell("Jean-Paul = X")).toBe("Jean-Paul = X")
    expect(csvCell("")).toBe("")
  })

  it("quotes separators, quotes and line breaks", () => {
    expect(csvCell("Reed; Alfred")).toBe('"Reed; Alfred"')
    expect(csvCell('Marsch "Alte Kameraden"')).toBe('"Marsch ""Alte Kameraden"""')
    expect(csvCell("a\nb")).toBe('"a\nb"')
    expect(csvCell("a\r\nb")).toBe('"a\r\nb"')
  })

  it("defuses formulas", () => {
    for (const start of ["=", "+", "-", "@", "\t"]) {
      expect(csvCell(`${start}1+1`)).toBe(`'${start}1+1`)
    }
    expect(csvCell("  =1+1")).toBe("'  =1+1")
    expect(csvCell('\r=HYPERLINK("x";"y")')).toBe('"\'\r=HYPERLINK(""x"";""y"")"')
  })
})

describe("buildGemaCsv", () => {
  it("writes BOM, header block, columns and rows with CRLF", () => {
    const csv = buildGemaCsv([["Verein", "MV; Bous"], ["Ort", "=Halle"]], columns, [row()])
    expect(csv).toBe(
      "\uFEFF" +
        'Verein;"MV; Bous"\r\n' +
        "Ort;'=Halle\r\n" +
        "\r\n" +
        "Nr.;Titel;Komponist;Bearbeiter;Dauer (Min.)\r\n" +
        "1;Abel Tasman;Kees Vlak;;7\r\n",
    )
  })
})

describe("countGaps", () => {
  it("counts blank composer, arranger and duration", () => {
    expect(countGaps([row(), row({ composer: "  ", duration: "" })])).toBe(4)
    expect(countGaps([])).toBe(0)
  })
})

describe("gemaFileName", () => {
  it("drops reserved characters", () => {
    expect(gemaFileName("Werkliste", " Früh/jahr: 2026? ", "2026-05-01T18:00:00Z")).toBe(
      "Werkliste_Früh-jahr-2026_2026-05-01.csv",
    )
    expect(gemaFileName("Werkliste", "???", "2026-05-01T18:00:00Z")).toBe("Werkliste_2026-05-01.csv")
  })
})

describe("buildGemaPrintHtml", () => {
  it("escapes values and leaves gaps to fill in", () => {
    const html = buildGemaPrintHtml("Werkliste", "de", [["Verein", "A & B"]], columns, [
      row({ title: "<img src=x onerror=alert(1)>" }),
    ])
    expect(html).toContain("<dd>A &amp; B</dd>")
    expect(html).toContain("&lt;img src=x onerror=alert(1)&gt;")
    expect(html).not.toContain("<img")
    expect(html.match(/<td class="gap">/g)).toHaveLength(1)
  })
})
