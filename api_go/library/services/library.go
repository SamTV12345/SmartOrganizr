// Package services holds the use cases around somebody's sheet music.
package services

import (
	"context"
	"errors"

	"api_go/kernel"
	"api_go/library/domain"

	"github.com/google/uuid"
)

// Printer puts PDFs together. What it cannot read it leaves out.
type Printer interface {
	Join(pdfs [][]byte) ([]byte, error)
}

type Library struct {
	elements domain.Elements
	authors  domain.Authors
	printer  Printer
}

func NewLibrary(elements domain.Elements, authors domain.Authors, printer Printer) *Library {
	return &Library{elements, authors, printer}
}

// View is a piece with everything one wants to read about it.
type View struct {
	domain.Note
	In         *domain.Folder
	ComposedBy domain.Author
	ArrangedBy *domain.Author
}

// views adds the authors.
func (s *Library) views(ctx context.Context, owner kernel.UserID, notes []domain.Note) ([]View, error) {
	var ids []string
	for _, note := range notes {
		for _, id := range []string{note.Composer, note.Arranger} {
			if id != "" {
				ids = append(ids, id)
			}
		}
	}
	known := map[string]domain.Author{}
	if len(ids) > 0 {
		authors, err := s.authors.Find(ctx, owner, ids)
		if err != nil {
			return nil, err
		}
		for _, author := range authors {
			known[author.ID] = author
		}
	}
	views := make([]View, 0, len(notes))
	for _, note := range notes {
		view := View{Note: note, ComposedBy: known[note.Composer]}
		if arranger, ok := known[note.Arranger]; ok {
			view.ArrangedBy = &arranger
		}
		views = append(views, view)
	}
	return views, nil
}

// placed also adds the folders.
func (s *Library) placed(ctx context.Context, owner kernel.UserID, notes []domain.Note) ([]View, error) {
	views, err := s.views(ctx, owner, notes)
	if err != nil || len(views) == 0 {
		return views, err
	}
	folders, err := s.elements.Folders(ctx, owner)
	if err != nil {
		return nil, err
	}
	byID := make(map[kernel.FolderID]*domain.Folder, len(folders))
	for i := range folders {
		byID[folders[i].ID] = &folders[i]
	}
	for i := range views {
		views[i].In = byID[views[i].Folder]
	}
	return views, nil
}

func (s *Library) Note(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (View, error) {
	note, err := s.elements.Note(ctx, owner, id)
	if err != nil {
		return View{}, err
	}
	views, err := s.placed(ctx, owner, []domain.Note{note})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

func (s *Library) Owns(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (bool, error) {
	_, err := s.elements.Note(ctx, owner, id)
	if errors.Is(err, domain.ErrNoteNotFound) {
		return false, nil
	}
	return err == nil, err
}

// Notes looks for a name, "" for all. A page of nil returns every piece.
func (s *Library) Notes(ctx context.Context, owner kernel.UserID, name string, page *int) ([]View, int, error) {
	notes, total, err := s.elements.Notes(ctx, owner, name, page)
	if err != nil {
		return nil, 0, err
	}
	views, err := s.placed(ctx, owner, notes)
	return views, total, err
}

// Find returns pieces of anybody. It is for other parts of the server.
func (s *Library) Find(ctx context.Context, ids []kernel.NoteID) ([]View, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	notes, err := s.elements.FindNotes(ctx, ids)
	if err != nil {
		return nil, err
	}
	byOwner := map[kernel.UserID][]domain.Note{}
	for _, note := range notes {
		byOwner[note.Owner] = append(byOwner[note.Owner], note)
	}
	var found []View
	for owner, notes := range byOwner {
		views, err := s.views(ctx, owner, notes)
		if err != nil {
			return nil, err
		}
		found = append(found, views...)
	}
	return found, nil
}

// Opened is a piece with those before and after it in its folder.
type Opened struct {
	Note           View
	Previous, Next *View
	Index          int
}

func (s *Library) Open(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (Opened, error) {
	view, err := s.Note(ctx, owner, id)
	if err != nil {
		return Opened{}, err
	}
	elements, err := s.elements.Children(ctx, owner, view.Folder)
	if err != nil {
		return Opened{}, err
	}
	previous, next, index, err := domain.Neighbours(elements, id)
	if err != nil {
		return Opened{}, err
	}
	opened := Opened{Note: view, Index: index}
	for target, note := range map[**View]*domain.Note{&opened.Previous: previous, &opened.Next: next} {
		if note == nil {
			continue
		}
		views, err := s.views(ctx, owner, []domain.Note{*note})
		if err != nil {
			return Opened{}, err
		}
		*target = &views[0]
	}
	return opened, nil
}

// check makes sure that everything a piece refers to is the owner's.
func (s *Library) check(ctx context.Context, note domain.Note) error {
	for id, problem := range map[string]error{note.Composer: domain.ErrComposer, note.Arranger: domain.ErrArranger} {
		if id == "" {
			continue
		}
		if _, err := s.authors.Get(ctx, note.Owner, id); errors.Is(err, domain.ErrAuthorNotFound) {
			return problem
		} else if err != nil {
			return err
		}
	}
	return s.checkFolder(ctx, note.Owner, note.Folder)
}

func (s *Library) checkFolder(ctx context.Context, owner kernel.UserID, id kernel.FolderID) error {
	_, err := s.elements.Folder(ctx, owner, id)
	if errors.Is(err, domain.ErrFolderNotFound) {
		return domain.ErrNoParent
	}
	return err
}

func (s *Library) AddNote(ctx context.Context, note domain.Note) (View, error) {
	if err := s.check(ctx, note); err != nil {
		return View{}, err
	}
	note.ID = kernel.NoteID(uuid.NewString())
	if err := s.elements.CreateNote(ctx, note); err != nil {
		return View{}, err
	}
	return s.Note(ctx, note.Owner, note.ID)
}

// ChangeNote changes what is written about a piece. Without a composer it keeps the one it has.
func (s *Library) ChangeNote(ctx context.Context, changed domain.Note) (View, error) {
	known, err := s.elements.Note(ctx, changed.Owner, changed.ID)
	if err != nil {
		return View{}, err
	}
	known.Name, known.Description, known.Pages, known.Arranger = changed.Name, changed.Description, changed.Pages, changed.Arranger
	if changed.Composer != "" {
		known.Composer = changed.Composer
	}
	if err := s.check(ctx, known); err != nil {
		return View{}, err
	}
	if err := s.elements.ChangeNote(ctx, known); err != nil {
		return View{}, err
	}
	return s.Note(ctx, known.Owner, known.ID)
}

func (s *Library) Folders(ctx context.Context, owner kernel.UserID) ([]domain.Folder, error) {
	return s.elements.Folders(ctx, owner)
}

// TopFolders are those in no other folder.
func (s *Library) TopFolders(ctx context.Context, owner kernel.UserID) ([]domain.Folder, error) {
	folders, err := s.elements.Folders(ctx, owner)
	var top []domain.Folder
	for _, folder := range folders {
		if folder.Parent == "" {
			top = append(top, folder)
		}
	}
	return top, err
}

func (s *Library) SearchFolders(ctx context.Context, owner kernel.UserID, name string, page int) ([]domain.Folder, int, error) {
	return s.elements.SearchFolders(ctx, owner, name, page)
}

// Entry is something in a folder: either a folder or a piece.
type Entry struct {
	Folder *domain.Folder
	Note   *View
}

func (s *Library) Children(ctx context.Context, owner kernel.UserID, id kernel.FolderID) ([]Entry, error) {
	elements, err := s.elements.Children(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	var notes []domain.Note
	for _, element := range elements {
		if element.Note != nil {
			notes = append(notes, *element.Note)
		}
	}
	views, err := s.views(ctx, owner, notes)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(elements))
	for _, element := range elements {
		if element.Folder != nil {
			entries = append(entries, Entry{Folder: element.Folder})
			continue
		}
		entries = append(entries, Entry{Note: &views[0]})
		views = views[1:]
	}
	return entries, nil
}

// AddFolder also returns the folder it is in.
func (s *Library) AddFolder(ctx context.Context, folder domain.Folder) (domain.Folder, *domain.Folder, error) {
	var parent *domain.Folder
	if folder.Parent != "" {
		known, err := s.elements.Folder(ctx, folder.Owner, folder.Parent)
		if errors.Is(err, domain.ErrFolderNotFound) {
			return folder, nil, domain.ErrNoParent
		}
		if err != nil {
			return folder, nil, err
		}
		parent = &known
	}
	folder.ID = kernel.FolderID(uuid.NewString())
	if err := s.elements.CreateFolder(ctx, folder); err != nil {
		return folder, nil, err
	}
	created, err := s.elements.Folder(ctx, folder.Owner, folder.ID)
	return created, parent, err
}

func (s *Library) ChangeFolder(ctx context.Context, changed domain.Folder) (domain.Folder, error) {
	if _, err := s.elements.Folder(ctx, changed.Owner, changed.ID); err != nil {
		return changed, err
	}
	if err := s.mayMove(ctx, changed.Owner, changed.ID, changed.Parent); err != nil {
		return changed, err
	}
	if err := s.elements.ChangeFolder(ctx, changed); err != nil {
		return changed, err
	}
	return s.elements.Folder(ctx, changed.Owner, changed.ID)
}

// mayMove keeps folders out of themselves, where nobody would find them again.
func (s *Library) mayMove(ctx context.Context, owner kernel.UserID, id, into kernel.FolderID) error {
	for into != "" {
		if into == id {
			return domain.ErrIntoItself
		}
		folder, err := s.elements.Folder(ctx, owner, into)
		if errors.Is(err, domain.ErrFolderNotFound) {
			return domain.ErrNoParent
		}
		if err != nil {
			return err
		}
		into = folder.Parent
	}
	return nil
}

// Move puts a folder or a piece into another folder.
func (s *Library) Move(ctx context.Context, owner kernel.UserID, element string, into kernel.FolderID) error {
	folder, err := s.elements.Folder(ctx, owner, kernel.FolderID(element))
	if errors.Is(err, domain.ErrFolderNotFound) {
		if err := s.checkFolder(ctx, owner, into); err != nil {
			return err
		}
		if _, err := s.elements.Note(ctx, owner, kernel.NoteID(element)); err != nil {
			return err
		}
		return s.elements.MoveNotes(ctx, owner, []kernel.NoteID{kernel.NoteID(element)}, into)
	}
	if err != nil {
		return err
	}
	if err := s.mayMove(ctx, owner, folder.ID, into); err != nil {
		return err
	}
	folder.Parent = into
	return s.elements.ChangeFolder(ctx, folder)
}

// Delete removes a folder with everything in it, or a piece.
func (s *Library) Delete(ctx context.Context, owner kernel.UserID, element string) error {
	_, err := s.elements.Folder(ctx, owner, kernel.FolderID(element))
	if err == nil {
		return s.elements.DeleteFolder(ctx, owner, kernel.FolderID(element))
	}
	if !errors.Is(err, domain.ErrFolderNotFound) {
		return err
	}
	if _, err := s.elements.Note(ctx, owner, kernel.NoteID(element)); err != nil {
		return err
	}
	return s.elements.DeleteNote(ctx, owner, kernel.NoteID(element))
}

// Export joins the PDFs of all pieces right in the folder.
func (s *Library) Export(ctx context.Context, owner kernel.UserID, id kernel.FolderID) ([]byte, error) {
	if _, err := s.elements.Folder(ctx, owner, id); err != nil {
		return nil, err
	}
	pdfs, err := s.elements.PDFs(ctx, owner, id)
	if err != nil {
		return nil, err
	}
	joined, err := s.printer.Join(pdfs)
	if err == nil && len(joined) == 0 {
		err = domain.ErrNothingToPrint
	}
	return joined, err
}
