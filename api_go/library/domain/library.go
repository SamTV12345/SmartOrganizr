// Package domain holds what somebody owns in sheet music: folders, pieces and the people
// who wrote them.
package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

type Folder struct {
	ID          kernel.FolderID
	Owner       kernel.UserID
	Name        string
	Description string
	Parent      kernel.FolderID // "" at the top
	CreatedAt   time.Time
}

// Note is a piece. Its pages belong to the context sheets; here only counts whether there are any.
type Note struct {
	ID          kernel.NoteID
	Owner       kernel.UserID
	Folder      kernel.FolderID
	Name        string
	Description string
	Composer    string // ids of authors, "" if nobody is known
	Arranger    string
	Pages       int
	HasPDF      bool
	CreatedAt   time.Time
	Wikidata    string
	Year        *int16
	Genre       string
	Number      *int // the one stamped on the paper
}

// Element is something in a folder: either a folder or a piece.
type Element struct {
	Folder *Folder
	Note   *Note
}

var (
	ErrFolderNotFound = fault.New(fault.NotFound, "folder not found")
	ErrNoParent       = fault.New(fault.Conflict, "Parent folder not found")
	ErrIntoItself     = fault.New(fault.Conflict, "a folder cannot be moved into itself")
	ErrNoteNotFound   = fault.New(fault.NotFound, "note not found")
	ErrComposer       = fault.New(fault.Invalid, "composer not found")
	ErrArranger       = fault.New(fault.Invalid, "arranger not found")
	ErrNothingToPrint = fault.New(fault.NotFound, "folder contains no notes with a PDF")
)

// PageSize is how long the pages of lists are.
const PageSize = 50

// Neighbours returns the pieces around one, without the folders in between.
func Neighbours(elements []Element, id kernel.NoteID) (previous, next *Note, index int, err error) {
	index = -1
	for i, element := range elements {
		switch {
		case element.Note == nil:
		case element.Note.ID == id:
			index = i
		case index < 0:
			previous = element.Note
		default:
			return previous, element.Note, index, nil
		}
	}
	if index < 0 {
		return nil, nil, -1, ErrNoteNotFound
	}
	return previous, nil, index, nil
}

type Elements interface {
	Folder(ctx context.Context, owner kernel.UserID, id kernel.FolderID) (Folder, error)
	Folders(ctx context.Context, owner kernel.UserID) ([]Folder, error)
	SearchFolders(ctx context.Context, owner kernel.UserID, name string, page int) (found []Folder, total int, err error)
	CreateFolder(ctx context.Context, folder Folder) error
	ChangeFolder(ctx context.Context, folder Folder) error
	// DeleteFolder also deletes what is in it.
	DeleteFolder(ctx context.Context, owner kernel.UserID, id kernel.FolderID) error
	Children(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) ([]Element, error)

	Note(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (Note, error)
	// Notes looks for a name, "" for all. A page of nil returns every piece.
	Notes(ctx context.Context, owner kernel.UserID, name string, page *int) (found []Note, total int, err error)
	NotesOfAuthor(ctx context.Context, owner kernel.UserID, author string) ([]Note, error)
	// FindNotes returns pieces of anybody and leaves out those that do not exist.
	FindNotes(ctx context.Context, ids []kernel.NoteID) ([]Note, error)
	CreateNote(ctx context.Context, note Note) error
	ChangeNote(ctx context.Context, note Note) error
	DeleteNote(ctx context.Context, owner kernel.UserID, id kernel.NoteID) error
	MoveNotes(ctx context.Context, owner kernel.UserID, ids []kernel.NoteID, folder kernel.FolderID) error
	// PDFs returns what the pieces of a folder have.
	PDFs(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) ([][]byte, error)
}

// Author is whoever composed or arranged something.
type Author struct {
	ID          string
	Name        string
	Extra       string
	Wikidata    string
	Born, Died  *int16
	Description string // only from the catalogue
}

var (
	ErrAuthorNotFound = fault.New(fault.NotFound, "Author not found")
	ErrAuthorExists   = fault.New(fault.Conflict, "this author already exists")
)

// SameName says that an author from the catalogue may be one of these, which nobody has
// confirmed yet.
type SameName struct {
	Incoming   Author
	Candidates []Author
}

func (SameName) Error() string { return "an author with this name already exists" }

// Among finds an author of the catalogue among those the user has: by the id, or by the
// name if that one has no id yet, which somebody has to confirm.
func (a Author) Among(sameID *Author, sameName []Author) (*Author, error) {
	if sameID != nil {
		return sameID, nil
	}
	var candidates []Author
	for _, known := range sameName {
		if known.Wikidata == "" {
			candidates = append(candidates, known)
		}
	}
	if len(candidates) > 0 {
		return nil, SameName{a, candidates}
	}
	return nil, nil
}

type Authors interface {
	Get(ctx context.Context, owner kernel.UserID, id string) (Author, error)
	Find(ctx context.Context, owner kernel.UserID, ids []string) ([]Author, error)
	All(ctx context.Context, owner kernel.UserID) ([]Author, error)
	// Search looks in names and in what is written about them.
	Search(ctx context.Context, owner kernel.UserID, text string, page int) (found []Author, total int, err error)
	Suggest(ctx context.Context, owner kernel.UserID, text string) ([]Author, error)
	ByName(ctx context.Context, owner kernel.UserID, name string) ([]Author, error)
	ByWikidata(ctx context.Context, owner kernel.UserID, id string) (*Author, error)
	Create(ctx context.Context, owner kernel.UserID, author Author) error
	Change(ctx context.Context, owner kernel.UserID, author Author) error
	// Delete also deletes what the author composed.
	Delete(ctx context.Context, owner kernel.UserID, id string) error
}

// Work is a piece as a catalogue knows it.
type Work struct {
	ID          string
	Name        string
	Description string
	Composer    *Author
	// CoComposers do not fit into a piece, which has one composer.
	CoComposers []Author
	Year        *int16
	Genre       string
}

// About is the description of the piece, with the names that find no other place.
func (w Work) About() string {
	var names []string
	for _, composer := range w.CoComposers {
		if composer.Name != "" {
			names = append(names, composer.Name)
		}
	}
	about := []string{}
	if w.Description != "" {
		about = append(about, w.Description)
	}
	if len(names) > 0 {
		about = append(about, "Co-composed with "+strings.Join(names, ", "))
	}
	return strings.Join(about, " — ")
}

var (
	ErrWorkInput = fault.New(fault.Invalid, "wikidataId and parentId are required")
	ErrCatalogue = fault.New(fault.Outside, "wikidata lookup failed")
)

type Concert struct {
	ID          string
	Owner       kernel.UserID
	Title       string
	Description string
	Location    string
	Hints       string
	Due         time.Time
	Program     []kernel.NoteID
}

var (
	ErrConcertNotFound = fault.New(fault.NotFound, "concert not found")
	ErrNotOwned        = fault.New(fault.Forbidden, "note does not belong to user")
)

type Concerts interface {
	Get(ctx context.Context, owner kernel.UserID, id string) (Concert, error)
	// List has the latest first and leaves out what is played.
	List(ctx context.Context, owner kernel.UserID) ([]Concert, error)
	Create(ctx context.Context, concert Concert) error
	Change(ctx context.Context, concert Concert) error
	Delete(ctx context.Context, owner kernel.UserID, id string) error
}
