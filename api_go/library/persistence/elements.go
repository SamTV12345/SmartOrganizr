// Package persistence keeps folders, pieces and what is known about them in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/library/domain"
	"api_go/library/persistence/sqlc"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

const (
	folderType = "folder"
	noteType   = "note"
)

// or replaces "no row" by what that means here.
func or(err, missing error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	return err
}

func year(value *int16) sql.NullInt16 {
	if value == nil {
		return sql.NullInt16{}
	}
	return sql.NullInt16{Int16: *value, Valid: true}
}

func yearPtr(value sql.NullInt16) *int16 {
	if !value.Valid {
		return nil
	}
	return &value.Int16
}

type Elements struct{ db *sql.DB }

var _ domain.Elements = Elements{}

func NewElements(db *sql.DB) Elements { return Elements{db} }

// row is what all queries for elements return. It never has the PDF.
type row = sqlc.GetElementRow

func toFolder(r row) domain.Folder {
	return domain.Folder{
		ID: kernel.FolderID(r.ID), Owner: kernel.UserID(r.UserIDFk.String), Name: r.Name.String, Description: r.Description.String,
		Parent: kernel.FolderID(r.Parent.String), CreatedAt: r.CreationDate.Time,
	}
}

func toNote(r row) domain.Note {
	return domain.Note{
		ID: kernel.NoteID(r.ID), Owner: kernel.UserID(r.UserIDFk.String), Folder: kernel.FolderID(r.Parent.String), Name: r.Name.String,
		Description: r.Description.String, Composer: r.ComposerIDFk.String, Arranger: r.ArrangerIDFk.String, Pages: int(r.NumberOfPages.Int32),
		HasPDF: r.HasPdf.Bool, CreatedAt: r.CreationDate.Time, Wikidata: r.WikidataID.String, Year: yearPtr(r.CompositionYear),
		Genre: r.Genre.String, Number: sqlnull.IntPtr(r.InventoryNo),
	}
}

func (r Elements) Folder(ctx context.Context, owner kernel.UserID, id kernel.FolderID) (domain.Folder, error) {
	found, err := sqlc.New(r.db).GetElement(ctx, sqlc.GetElementParams{ID: string(id), UserIDFk: sqlnull.Text(owner), Type: folderType})
	return toFolder(found), or(err, domain.ErrFolderNotFound)
}

func (r Elements) Folders(ctx context.Context, owner kernel.UserID) ([]domain.Folder, error) {
	rows, err := sqlc.New(r.db).ListFolders(ctx, sqlnull.Text(owner))
	folders := make([]domain.Folder, 0, len(rows))
	for _, found := range rows {
		folders = append(folders, toFolder(row(found)))
	}
	return folders, err
}

func (r Elements) SearchFolders(ctx context.Context, owner kernel.UserID, name string, page int) ([]domain.Folder, int, error) {
	queries := sqlc.New(r.db)
	total, err := queries.CountFolders(ctx, sqlc.CountFoldersParams{Owner: sqlnull.Text(owner), Text: name})
	if err != nil {
		return nil, 0, err
	}
	rows, err := queries.SearchFolders(ctx, sqlc.SearchFoldersParams{Owner: sqlnull.Text(owner), Text: name, Limit: domain.PageSize, Offset: offset(page)})
	folders := make([]domain.Folder, 0, len(rows))
	for _, found := range rows {
		folders = append(folders, toFolder(row(found)))
	}
	return folders, int(total), err
}

func offset(page int) int32 { return int32(max(page, 0) * domain.PageSize) }

func (r Elements) CreateFolder(ctx context.Context, folder domain.Folder) error {
	return sqlc.New(r.db).CreateElement(ctx, sqlc.CreateElementParams{
		ID: string(folder.ID), Type: folderType, UserIDFk: sqlnull.Text(folder.Owner), Parent: sqlnull.Text(folder.Parent),
		Name: sqlnull.TextOf(&folder.Name), Description: sqlnull.TextOf(&folder.Description),
	})
}

func (r Elements) ChangeFolder(ctx context.Context, folder domain.Folder) error {
	return sqlc.New(r.db).UpdateFolder(ctx, sqlc.UpdateFolderParams{
		ID: string(folder.ID), UserIDFk: sqlnull.Text(folder.Owner), Parent: sqlnull.Text(folder.Parent),
		Name: sqlnull.TextOf(&folder.Name), Description: sqlnull.TextOf(&folder.Description),
	})
}

// DeleteFolder first takes the pieces out of the concerts; the folder then takes along
// everything in it (ON DELETE CASCADE).
func (r Elements) DeleteFolder(ctx context.Context, owner kernel.UserID, id kernel.FolderID) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		for folders := []string{string(id)}; len(folders) > 0; folders = folders[1:] {
			children, err := queries.ListChildren(ctx, sqlc.ListChildrenParams{Parent: sqlnull.Text(folders[0]), UserIDFk: sqlnull.Text(owner)})
			if err != nil {
				return err
			}
			var notes []string
			for _, child := range children {
				if child.Type == folderType {
					folders = append(folders, child.ID)
				} else {
					notes = append(notes, child.ID)
				}
			}
			if err := queries.RemoveFromConcerts(ctx, notes); err != nil {
				return err
			}
		}
		return queries.DeleteElement(ctx, sqlc.DeleteElementParams{ID: string(id), UserIDFk: sqlnull.Text(owner)})
	})
}

func (r Elements) Children(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) ([]domain.Element, error) {
	rows, err := sqlc.New(r.db).ListChildren(ctx, sqlc.ListChildrenParams{Parent: sqlnull.Text(folder), UserIDFk: sqlnull.Text(owner)})
	elements := make([]domain.Element, 0, len(rows))
	for _, found := range rows {
		if found.Type == folderType {
			folder := toFolder(row(found))
			elements = append(elements, domain.Element{Folder: &folder})
		} else {
			note := toNote(row(found))
			elements = append(elements, domain.Element{Note: &note})
		}
	}
	return elements, err
}

func (r Elements) Note(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (domain.Note, error) {
	found, err := sqlc.New(r.db).GetElement(ctx, sqlc.GetElementParams{ID: string(id), UserIDFk: sqlnull.Text(owner), Type: noteType})
	return toNote(found), or(err, domain.ErrNoteNotFound)
}

const everything = 1<<31 - 1

func (r Elements) Notes(ctx context.Context, owner kernel.UserID, name string, page *int) ([]domain.Note, int, error) {
	queries := sqlc.New(r.db)
	total, err := queries.CountNotes(ctx, sqlc.CountNotesParams{Owner: sqlnull.Text(owner), Text: name})
	if err != nil {
		return nil, 0, err
	}
	search := sqlc.SearchNotesParams{Owner: sqlnull.Text(owner), Text: name, Limit: everything}
	if page != nil {
		search.Limit, search.Offset = domain.PageSize, offset(*page)
	}
	rows, err := queries.SearchNotes(ctx, search)
	notes := make([]domain.Note, 0, len(rows))
	for _, found := range rows {
		notes = append(notes, toNote(row(found)))
	}
	return notes, int(total), err
}

func (r Elements) NotesOfAuthor(ctx context.Context, owner kernel.UserID, author string) ([]domain.Note, error) {
	rows, err := sqlc.New(r.db).ListNotesOfAuthor(ctx, sqlc.ListNotesOfAuthorParams{Owner: sqlnull.Text(owner), Author: sqlnull.Text(author)})
	notes := make([]domain.Note, 0, len(rows))
	for _, found := range rows {
		notes = append(notes, toNote(row(found)))
	}
	return notes, err
}

func (r Elements) FindNotes(ctx context.Context, ids []kernel.NoteID) ([]domain.Note, error) {
	rows, err := sqlc.New(r.db).FindNotes(ctx, sqlnull.Strings(ids))
	notes := make([]domain.Note, 0, len(rows))
	for _, found := range rows {
		notes = append(notes, toNote(row(found)))
	}
	return notes, err
}

func (r Elements) CreateNote(ctx context.Context, note domain.Note) error {
	return sqlc.New(r.db).CreateElement(ctx, sqlc.CreateElementParams{
		ID: string(note.ID), Type: noteType, UserIDFk: sqlnull.Text(note.Owner), Parent: sqlnull.Text(note.Folder),
		Name: sqlnull.TextOf(&note.Name), Description: sqlnull.TextOf(&note.Description), ComposerIDFk: sqlnull.Text(note.Composer),
		ArrangerIDFk: sqlnull.Text(note.Arranger), NumberOfPages: sqlnull.Int(&note.Pages), WikidataID: sqlnull.Text(note.Wikidata),
		CompositionYear: year(note.Year), Genre: sqlnull.Text(note.Genre),
	})
}

func (r Elements) ChangeNote(ctx context.Context, note domain.Note) error {
	return sqlc.New(r.db).UpdateNote(ctx, sqlc.UpdateNoteParams{
		ID: string(note.ID), UserIDFk: sqlnull.Text(note.Owner), Name: sqlnull.TextOf(&note.Name), Description: sqlnull.TextOf(&note.Description),
		ComposerIDFk: sqlnull.Text(note.Composer), ArrangerIDFk: sqlnull.Text(note.Arranger), NumberOfPages: sqlnull.Int(&note.Pages),
	})
}

func (r Elements) DeleteNote(ctx context.Context, owner kernel.UserID, id kernel.NoteID) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.RemoveFromConcerts(ctx, []string{string(id)}); err != nil {
			return err
		}
		return queries.DeleteElement(ctx, sqlc.DeleteElementParams{ID: string(id), UserIDFk: sqlnull.Text(owner)})
	})
}

func (r Elements) MoveNotes(ctx context.Context, owner kernel.UserID, ids []kernel.NoteID, folder kernel.FolderID) error {
	return sqlc.New(r.db).MoveNotes(ctx, sqlc.MoveNotesParams{Folder: sqlnull.Text(folder), Owner: sqlnull.Text(owner), Ids: sqlnull.Strings(ids)})
}

func (r Elements) PDFs(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) ([][]byte, error) {
	rows, err := sqlc.New(r.db).ListPDFs(ctx, sqlc.ListPDFsParams{Parent: sqlnull.Text(folder), UserIDFk: sqlnull.Text(owner)})
	pdfs := make([][]byte, 0, len(rows))
	for _, pdf := range rows {
		pdfs = append(pdfs, []byte(pdf.String))
	}
	return pdfs, err
}
