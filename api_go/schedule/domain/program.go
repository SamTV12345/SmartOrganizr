package domain

import (
	"context"
	"strings"
	"unicode"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Entry is a piece on the program of an event.
type Entry struct {
	ID    string
	Title string
	// Note is the piece in the library of whoever wrote the program, Score the one in the
	// club's archive. Either may be "".
	Note     kernel.NoteID
	Score    kernel.ScoreID
	Position int
	Minutes  *int
	Text     *string
}

var (
	ErrEntryTitle    = fault.New(fault.Invalid, "each program entry needs a title")
	ErrEntryScore    = fault.New(fault.Invalid, "program entry links an unknown score")
	ErrEntryNotFound = fault.New(fault.NotFound, "not found")
)

// NewProgram takes the entries in their order.
func NewProgram(entries []Entry, newID func() string) ([]Entry, error) {
	program := make([]Entry, 0, len(entries))
	for i, entry := range entries {
		entry.ID, entry.Position, entry.Title = newID(), i, strings.TrimSpace(entry.Title)
		entry.Note, entry.Score = kernel.NoteID(strings.TrimSpace(string(entry.Note))), kernel.ScoreID(strings.TrimSpace(string(entry.Score)))
		if entry.Title == "" {
			return nil, ErrEntryTitle
		}
		program = append(program, entry)
	}
	return program, nil
}

type Programs interface {
	Get(ctx context.Context, event kernel.EventID) ([]Entry, error)
	Replace(ctx context.Context, event kernel.EventID, program []Entry) error
}

// Piece is something in a library.
type Piece struct {
	ID       kernel.NoteID
	Owner    kernel.UserID
	Name     string
	Wikidata string
	HasPDF   bool
	Composer string
	Arranger string
}

// Match says how a piece of the program was found among what a member has.
type Match string

const (
	MatchPart       Match = "part"       // the member's part from the archive
	MatchChoosePart Match = "choosePart" // the archive has parts, but none is known to be theirs
	MatchOwn        Match = "own"        // the very piece is in their library
	MatchWikidata   Match = "wikidata"   // the same work is in their library
	MatchTitle      Match = "title"      // a piece with this title is in their library
	MatchNone       Match = "none"
)

// Selection is what a member plays of a score of the archive.
type Selection struct {
	Part    *ScorePart
	Options []ScorePart // parts of the member's own section first
}

type ScorePart struct {
	ID         kernel.PartID
	Name       string
	OwnSection bool
}

// PlaylistItem is an entry with what a member can open for it.
type PlaylistItem struct {
	Entry
	Match    Match
	Playable bool          // there is a PDF
	Own      kernel.NoteID // the piece in the member's library, "" if there is none
	Part     *ScorePart
	Parts    []ScorePart
}

func (i PlaylistItem) opens() bool { return i.Playable || i.Match == MatchChoosePart }

// NormalizeTitle makes "Böhmischer Traum!" and "bohmischer  traum" the same.
func NormalizeTitle(title string) string {
	title = accents.Replace(strings.ToLower(strings.TrimSpace(title)))
	words := strings.FieldsFunc(title, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Join(words, " ")
}

var accents = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss", "é", "e", "è", "e", "à", "a", "á", "a", "ó", "o", "í", "i", "ñ", "n", "ç", "c")

// library finds pieces of one member.
type library struct {
	byID     map[kernel.NoteID]Piece
	byWork   map[string]Piece
	byTitles map[string]Piece
}

func newLibrary(pieces []Piece) library {
	l := library{map[kernel.NoteID]Piece{}, map[string]Piece{}, map[string]Piece{}}
	// Among equals one with a PDF wins, since the player needs something to show.
	add := func(index map[string]Piece, key string, piece Piece) {
		if known, taken := index[key]; !taken || !known.HasPDF && piece.HasPDF {
			index[key] = piece
		}
	}
	for _, piece := range pieces {
		l.byID[piece.ID] = piece
		add(l.byWork, piece.Wikidata, piece)
		add(l.byTitles, NormalizeTitle(piece.Name), piece)
	}
	delete(l.byWork, "")
	delete(l.byTitles, "")
	return l
}

func (l library) find(entry Entry, work string) (Piece, Match) {
	if piece, ok := l.byID[entry.Note]; ok {
		return piece, MatchOwn
	}
	if piece, ok := l.byWork[work]; ok {
		return piece, MatchWikidata
	}
	if piece, ok := l.byTitles[NormalizeTitle(entry.Title)]; ok {
		return piece, MatchTitle
	}
	return Piece{}, MatchNone
}

// Playlist finds for every entry what a member can play from. sources are the pieces the
// entries point to, which usually belong to somebody else.
func Playlist(program []Entry, sources map[kernel.NoteID]Piece, own []Piece, selections map[kernel.ScoreID]Selection) []PlaylistItem {
	pieces, items := newLibrary(own), make([]PlaylistItem, 0, len(program))
	for _, entry := range program {
		piece, match := pieces.find(entry, sources[entry.Note].Wikidata)
		item := PlaylistItem{Entry: entry, Match: match, Playable: piece.HasPDF, Own: piece.ID}
		items = append(items, item.with(selections[entry.Score]))
	}
	return items
}

// with lets the member's part from the archive win over the library. Without one the member
// is asked to choose, unless the library has something to play.
func (i PlaylistItem) with(selection Selection) PlaylistItem {
	if i.Score == "" || len(selection.Options) == 0 {
		return i
	}
	i.Parts = selection.Options
	switch {
	case selection.Part != nil:
		i.Part, i.Own, i.Playable, i.Match = selection.Part, "", true, MatchPart
	case !i.Playable:
		i.Own, i.Match = "", MatchChoosePart
	}
	return i
}

// Work is a played piece for the report to GEMA. What nobody knows is said to be missing.
type Work struct {
	Entry    Entry
	Composer string
	Arranger string
	Source   string // "score", "note" or "none"
	Minutes  *int
	Missing  []string
}

// NewWork takes composer and arranger from one source only: score and piece may be
// different arrangements.
func NewWork(entry Entry, score, piece Credits) Work {
	work := Work{Entry: entry, Source: "none", Missing: []string{}}
	score, piece = score.trimmed(), piece.trimmed()
	switch {
	case score != (Credits{}):
		work.Source, work.Composer, work.Arranger = "score", score.Composer, score.Arranger
	case piece != (Credits{}):
		work.Source, work.Composer, work.Arranger = "note", piece.Composer, piece.Arranger
	}
	if entry.Minutes != nil && *entry.Minutes > 0 {
		work.Minutes = entry.Minutes
	}
	if work.Composer == "" {
		work.Missing = append(work.Missing, "composer")
	}
	if work.Arranger == "" {
		work.Missing = append(work.Missing, "arranger")
	}
	if work.Minutes == nil {
		work.Missing = append(work.Missing, "duration")
	}
	return work
}

// Credits say who wrote and who arranged a piece.
type Credits struct{ Composer, Arranger string }

func (c Credits) trimmed() Credits {
	return Credits{strings.TrimSpace(c.Composer), strings.TrimSpace(c.Arranger)}
}
