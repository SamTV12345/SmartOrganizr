import type { RehearsalHint } from "@/src/api/types"

export type PieceOption = { key: string; title: string; scoreId?: string }

type Piece = { title?: string; scoreId?: string | null }

/** Select value of a piece: archive scores by id, everything else by title. */
export const pieceKey = (piece: Piece): string => {
    if (piece.scoreId) return `score:${piece.scoreId}`
    const title = piece.title?.trim()
    return title ? `title:${title}` : ""
}

/** Pieces to pick from: the event's program first, then the archive scores that are not in it. */
export const buildPieceOptions = (
    program: Piece[],
    scores: { id?: string; title?: string }[],
): { program: PieceOption[]; archive: PieceOption[] } => {
    const seen = new Set<string>()
    const collect = (pieces: Piece[]) =>
        pieces.flatMap((p) => {
            const key = pieceKey(p)
            if (!key || !p.title?.trim() || seen.has(key)) return []
            seen.add(key)
            return [{ key, title: p.title.trim(), scoreId: p.scoreId ?? undefined }]
        })
    return {
        program: collect(program),
        archive: collect(scores.flatMap((s) => (s.id ? [{ title: s.title, scoreId: s.id }] : []))),
    }
}

export type Bars = { from?: number; to?: number }

/** Parses the two bar inputs; undefined when they are invalid. Mirrors the server's rule. */
export const parseBars = (from: string, to: string): Bars | undefined => {
    const parse = (raw: string) => (raw.trim() === "" ? undefined : Number(raw))
    const bars = { from: parse(from), to: parse(to) }
    const valid = (n?: number) => n === undefined || (Number.isInteger(n) && n >= 1 && n <= 9999)
    if (!valid(bars.from) || !valid(bars.to)) return undefined
    if (bars.to !== undefined && (bars.from === undefined || bars.from > bars.to)) return undefined
    return bars
}

/** "40–64", "40" or "" when the hint has no bars. */
export const formatBars = (from?: number | null, to?: number | null): string => {
    if (from == null) return ""
    return to == null || to === from ? String(from) : `${from}–${to}`
}

export const visibleHints = (hints: RehearsalHint[], showAll: boolean): RehearsalHint[] =>
    showAll ? hints : hints.filter((h) => h.forMe)

/** New id order after moving one hint up or down. */
export const movedIds = (hints: RehearsalHint[], index: number, dir: -1 | 1): string[] => {
    const ids = hints.map((h) => h.id)
    const target = index + dir
    if (target < 0 || target >= ids.length) return ids
    ;[ids[index], ids[target]] = [ids[target], ids[index]]
    return ids
}
