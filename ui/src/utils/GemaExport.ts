import { escapeHtml } from "@/src/utils/QrCode"

// Work list for a GEMA report: a plain table to type off, NOT an official format.

export type GemaRow = {
  position: number
  title: string
  composer: string
  arranger: string
  duration: string
}

export type GemaEditableField = "composer" | "arranger" | "duration"

export const GEMA_EDITABLE_FIELDS: GemaEditableField[] = ["composer", "arranger", "duration"]

/** Header lines (label, value) printed above the table. */
export type GemaHeader = [label: string, value: string][]

/** Column labels in the order position, title, composer, arranger, duration. */
export type GemaColumns = [string, string, string, string, string]

export const countGaps = (rows: GemaRow[]): number =>
  rows.reduce((sum, row) => sum + GEMA_EDITABLE_FIELDS.filter((f) => row[f].trim() === "").length, 0)

const rowCells = (row: GemaRow): string[] => [
  String(row.position),
  row.title,
  row.composer,
  row.arranger,
  row.duration,
]

/**
 * One CSV cell. A leading = + - @ (also after whitespace), tab or line break
 * would let Excel run the text as a formula, so such values get a leading
 * apostrophe.
 */
export const csvCell = (value: string): string => {
  const safe = /^(\s*[=+\-@]|[\t\r\n])/.test(value) ? `'${value}` : value
  return /[";\r\n]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

/** Semicolon separated, CRLF, with BOM so Excel reads the umlauts. */
export const buildGemaCsv = (header: GemaHeader, columns: GemaColumns, rows: GemaRow[]): string => {
  const lines = [...header, [], columns, ...rows.map(rowCells)]
  return "\uFEFF" + lines.map((cells) => cells.map(csvCell).join(";")).join("\r\n") + "\r\n"
}

/** File name without characters that are reserved on common systems. */
export const gemaFileName = (prefix: string, eventName: string, isoDate: string): string => {
  const name = eventName
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 60)
  return [prefix, name, isoDate.slice(0, 10)].filter(Boolean).join("_") + ".csv"
}

/** Printable page; gaps become an empty line to fill in by hand. */
export const buildGemaPrintHtml = (
  title: string,
  language: string,
  header: GemaHeader,
  columns: GemaColumns,
  rows: GemaRow[],
): string => {
  const cell = (value: string) =>
    value.trim() === "" ? '<td class="gap"></td>' : `<td>${escapeHtml(value)}</td>`
  return `<!doctype html>
<html lang="${escapeHtml(language)}">
<head>
<meta charset="utf-8">
<title>${escapeHtml(title)}</title>
<style>
  @page { margin: 1.5cm; }
  body { margin: 0; font-family: system-ui, sans-serif; font-size: 10.5pt; color: #000; }
  h1 { font-size: 16pt; margin: 0 0 0.4cm; }
  dl { display: grid; grid-template-columns: max-content 1fr; gap: 0.1cm 0.6cm; margin: 0 0 0.6cm; }
  dt { font-weight: 600; }
  dd { margin: 0; }
  table { width: 100%; border-collapse: collapse; }
  thead { display: table-header-group; }
  tr { break-inside: avoid; }
  th, td { border: 1px solid #999; padding: 0.15cm 0.2cm; text-align: left; vertical-align: top; overflow-wrap: anywhere; }
  .gap { height: 0.6cm; min-width: 1.5cm; }
</style>
</head>
<body>
  <h1>${escapeHtml(title)}</h1>
  <dl>${header.map(([label, value]) => `<dt>${escapeHtml(label)}</dt><dd>${escapeHtml(value)}</dd>`).join("")}</dl>
  <table>
    <thead><tr>${columns.map((c) => `<th>${escapeHtml(c)}</th>`).join("")}</tr></thead>
    <tbody>${rows.map((row) => `<tr>${rowCells(row).map(cell).join("")}</tr>`).join("")}</tbody>
  </table>
</body>
</html>`
}

/** Opens the print dialog. Returns false when the browser blocked the window. */
export const printGemaHtml = (html: string): boolean => {
  const printWindow = window.open("", "_blank", "width=900,height=700")
  if (!printWindow) return false
  printWindow.document.write(html)
  printWindow.document.close()
  printWindow.addEventListener("load", () => printWindow.print())
  return true
}
