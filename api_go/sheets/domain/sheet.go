// Package domain holds the rules about sheet music: its pages, the notes read from them,
// and what players keep about them. It knows neither the database nor HTTP.
package domain

import (
	"strings"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Sheet is what notes are read from: a piece of somebody's library or a part of a club.
type Sheet struct {
	note kernel.NoteID
	part kernel.PartID
}

func SheetOfNote(id kernel.NoteID) Sheet { return Sheet{note: id} }
func SheetOfPart(id kernel.PartID) Sheet { return Sheet{part: id} }

func (s Sheet) Note() kernel.NoteID { return s.note }
func (s Sheet) Part() kernel.PartID { return s.part }

// ID is unique among pieces and parts.
func (s Sheet) ID() string { return string(s.note) + string(s.part) }

// Key names a PDF in the play mode: the id of a piece or "part:<club>:<score>:<part>".
// What players keep under a key is private, so it does not matter whether the PDF is theirs.
type Key struct{ value string }

const maxKeyLength = 255

var ErrKey = fault.New(fault.Invalid, "invalid pdf key")

func NewKey(value string) (Key, error) {
	if value == "" || len(value) > maxKeyLength || strings.ContainsAny(value, " \t\r\n") {
		return Key{}, ErrKey
	}
	return Key{value}, nil
}

func KeyOfNote(id kernel.NoteID) Key { return Key{string(id)} }

func (k Key) String() string { return k.value }
