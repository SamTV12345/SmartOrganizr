package service

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/mappers"
	"api_go/models"
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type NoteService struct {
	Queries       *db.Queries
	Ctx           context.Context
	UserService   *UserService
	AuthorService *AuthorService
	FolderService *FolderService
}

type NoteWithAuthor struct {
	Note   db.Element
	Folder db.Element
}

// loadAuthorsByIds returns the user's authors for the given ids in a single
// query, keyed by id. It replaces per-note FindAuthorById lookups (N+1) — a
// LEFT JOIN + sqlc.embed of authors is not an option because embed cannot scan
// a NULL row (note without composer) into the non-nullable author columns.
// Missing or unloadable ids are simply absent from the map; callers fall back
// to an empty author, matching the previous per-id behavior.
func (n NoteService) loadAuthorsByIds(userId string, ids []string) map[string]db.Author {
	if len(ids) == 0 {
		return map[string]db.Author{}
	}
	authors, err := n.Queries.FindAuthorsByUserAndIds(n.Ctx, db.FindAuthorsByUserAndIdsParams{
		UserIDFk: db.NewSQLNullString(userId),
		Ids:      ids,
	})
	if err != nil {
		return map[string]db.Author{}
	}
	byID := make(map[string]db.Author, len(authors))
	for _, a := range authors {
		byID[a.ID] = a
	}
	return byID
}

// loadArrangerModel returns the arranger author for a note element, or nil if
// the note has no arranger (or it cannot be loaded). Same rationale as
// loadComposerEntity: the arranger is optional, so it is loaded separately by
// id instead of via a LEFT JOIN.
func (n NoteService) loadArrangerModel(note db.Element, userId string) *models.Author {
	if !note.ArrangerIDFk.Valid {
		return nil
	}
	author, err := n.Queries.FindAuthorById(n.Ctx, db.FindAuthorByIdParams{
		ID:       note.ArrangerIDFk.String,
		UserIDFk: db.NewSQLNullString(userId),
	})
	if err != nil {
		return nil
	}
	model := mappers.ConvertAuthorFromEntity(author)
	return &model
}

func (n NoteService) LoadAllNotes(userId string, page *int, nameStr *string) ([]models.Note, int, error) {

	var notes []NoteWithAuthor
	var numberOfElements int64
	if page == nil {
		if nameStr == nil {
			notesRetrieved, err := n.Queries.FindAllNotesByCreator(n.Ctx, db.NewSQLNullString(userId))
			if err != nil {
				return nil, 0, err
			}
			for _, note := range notesRetrieved {
				notes = append(notes, NoteWithAuthor{
					Note:   note.Element,
					Folder: note.Element_2,
				})
			}
			numberOfElements, err = n.Queries.CountFindAllNotesByCreator(n.Ctx, db.NewSQLNullString(userId))
			if err != nil {
				return nil, 0, err
			}
		} else {
			notesRetrieved, err := n.Queries.FindAllNotesByCreatorWithSearch(n.Ctx, db.FindAllNotesByCreatorWithSearchParams{
				UserIDFk: db.NewSQLNullString(userId),
				CONCAT:   db.NewSQLNullString(*nameStr),
			})
			if err != nil {
				return nil, 0, err
			}
			for _, note := range notesRetrieved {
				notes = append(notes, NoteWithAuthor{
					Note:   note.Element,
					Folder: note.Element_2,
				})
			}
			numberOfElements, err = n.Queries.CountFindAllNotesByCreatorWithSearch(n.Ctx, db.CountFindAllNotesByCreatorWithSearchParams{
				CONCAT:   db.NewSQLNullString(*nameStr),
				UserIDFk: db.NewSQLNullString(userId),
			})
			if err != nil {
				return nil, 0, err
			}
		}
	} else {
		if nameStr == nil {
			notesRetrieved, err := n.Queries.FindAllNotesByCreatorPaged(n.Ctx, db.FindAllNotesByCreatorPagedParams{
				UserIDFk: db.NewSQLNullString(userId),
				Limit:    constants.CurrentPageSize,
				Offset:   int32(*page * constants.CurrentPageSize),
			})
			if err != nil {
				return nil, 0, err
			}
			for _, note := range notesRetrieved {
				notes = append(notes, NoteWithAuthor{
					Note:   note.Element,
					Folder: note.Element_2,
				})
			}
			numberOfElements, err = n.Queries.CountFindAllNotesByCreator(n.Ctx, db.NewSQLNullString(userId))
			if err != nil {
				return nil, 0, err
			}
		} else {
			notesRetrieved, err := n.Queries.FindAllNotesByCreatorPagedWithSearch(n.Ctx, db.FindAllNotesByCreatorPagedWithSearchParams{
				UserIDFk: db.NewSQLNullString(userId),
				Limit:    constants.CurrentPageSize,
				Offset:   int32(*page * constants.CurrentPageSize),
				CONCAT:   nameStr,
			})
			if err != nil {
				return nil, 0, err
			}
			for _, note := range notesRetrieved {
				notes = append(notes, NoteWithAuthor{
					Note:   note.Element,
					Folder: note.Element_2,
				})
			}
			numberOfElements, err = n.Queries.CountFindAllNotesByCreatorWithSearch(n.Ctx, db.CountFindAllNotesByCreatorWithSearchParams{
				CONCAT:   db.NewSQLNullString(*nameStr),
				UserIDFk: db.NewSQLNullString(userId),
			})
			if err != nil {
				return nil, 0, err
			}
		}
	}

	authorIDs := make([]string, 0, len(notes))
	seenAuthorIDs := make(map[string]bool, len(notes))
	for _, noteDB := range notes {
		for _, fk := range []sql.NullString{noteDB.Note.ComposerIDFk, noteDB.Note.ArrangerIDFk} {
			if fk.Valid && !seenAuthorIDs[fk.String] {
				seenAuthorIDs[fk.String] = true
				authorIDs = append(authorIDs, fk.String)
			}
		}
	}
	authorsByID := n.loadAuthorsByIds(userId, authorIDs)

	var creator *models.User
	var modelNotes = make([]models.Note, 0)

	for _, noteDB := range notes {
		if creator == nil {
			user, err := n.UserService.LoadUser(userId)
			if err != nil {
				return nil, 0, err
			}
			creator = user
		}
		var note = db.ConvertNoteEntityToDBVersion(noteDB.Note)
		var folder = db.ConvertFolderEntityToDBVersion(noteDB.Folder)
		var composer db.Author
		if noteDB.Note.ComposerIDFk.Valid {
			composer = authorsByID[noteDB.Note.ComposerIDFk.String]
		}
		var author = mappers.ConvertAuthorFromEntity(composer)
		var modelNote = mappers.ConvertNoteFromEntity(note, *creator, author, &folder)
		if noteDB.Note.ArrangerIDFk.Valid {
			if arranger, ok := authorsByID[noteDB.Note.ArrangerIDFk.String]; ok {
				arrangerModel := mappers.ConvertAuthorFromEntity(arranger)
				modelNote.Arranger = &arrangerModel
			}
		}
		modelNotes = append(modelNotes, modelNote)
	}

	return modelNotes, int(numberOfElements), nil
}

func (n NoteService) LoadNote(noteId string, userId string) (models.Note, error) {
	noteDB, err := n.Queries.FindNoteById(n.Ctx, noteId)
	if err != nil {
		return models.Note{}, err
	}

	if noteDB.Element.UserIDFk.String != userId {
		return models.Note{}, errors.New("not author of note")
	}

	creator, err := n.UserService.LoadUser(userId)
	if err != nil {
		return models.Note{}, err
	}

	// Works from Wikidata do not always have a composer.
	var author models.Author
	if noteDB.Element.ComposerIDFk.String != "" {
		if author, err = n.AuthorService.LoadAuthorById(noteDB.Element.ComposerIDFk.String, userId); err != nil {
			return models.Note{}, err
		}
	}
	var note = db.ConvertNoteEntityToDBVersion(noteDB.Element)
	var folder = db.ConvertFolderEntityToDBVersion(noteDB.Element_2)
	var parent = mappers.ConvertFolderFromEntity(folder, *creator)
	var noteModel = mappers.ConvertNoteFromEntityWithFolderModel(note, *creator, author, &parent)
	noteModel.Arranger = n.loadArrangerModel(noteDB.Element, userId)
	return noteModel, nil
}

func (n NoteService) LoadNoteByParent(noteId string, userId string) (searchedNote *models.Note, previousNote *models.Note, nextNote *models.Note, index int, err error) {
	foundNote, err := n.LoadNote(noteId, userId)

	if err != nil {
		return nil, nil, nil, -1, err
	}

	if err = n.FolderService.loadSubElements(foundNote.Parent, foundNote.Creator); err != nil {
		return nil, nil, nil, -1, err
	}

	var subElements = foundNote.Parent.Elements

	previousNote, nextNote, index, err = findPreviousAndNextNote(noteId, subElements)
	if err != nil {
		return nil, nil, nil, -1, err
	}

	return &foundNote, previousNote, nextNote, index, nil
}

// findPreviousAndNextNote looks for the notes around one; subfolders in between are skipped.
func findPreviousAndNextNote(noteId string, elements []models.Element) (previous *models.Note, next *models.Note, index int, err error) {
	index = -1
	for i, element := range elements {
		note, ok := element.(models.Note)
		switch {
		case !ok:
			continue
		case note.Id == noteId:
			index = i
		case index < 0:
			previous = &note
		default:
			return previous, &note, index, nil
		}
	}
	if index < 0 {
		return nil, nil, -1, errors.New("note not found")
	}
	return previous, nil, index, nil
}

func (n NoteService) DeleteNote(userId string, noteId string) error {
	var noteToDelete, err = n.Queries.FindNoteById(context.Background(), noteId)
	if err != nil {
		return err
	}
	if noteToDelete.Element.UserIDFk.String != userId {
		return errors.New("not author of note")
	}

	err = n.Queries.DeleteNotesInConcertByNoteId(context.Background(), noteId)
	if err != nil {
		return err
	}

	err = n.Queries.DeleteNote(n.Ctx, db.DeleteNoteParams{
		ID: noteId,
		UserIDFk: sql.NullString{
			String: userId,
			Valid:  true,
		},
	})
	return err
}

func (n NoteService) CreateNote(userId string, note dto.NotePostDto) (*models.Note, error) {
	var noteId, _ = uuid.NewRandom()
	var pdfContent = db.NewSQLNullString(note.PdfContent)
	var _, err = n.Queries.CreateNote(n.Ctx, db.CreateNoteParams{
		ID:            noteId.String(),
		Name:          db.NewSQLNullString(note.Name),
		Description:   db.NewSQLNullString(note.Description),
		UserIDFk:      db.NewSQLNullString(userId),
		ComposerIDFk:  db.NewSQLNullString(note.AuthorId),
		ArrangerIDFk:  db.NewNullableSQLString(note.ArrangerId),
		Parent:        db.NewSQLNullString(note.ParentId),
		NumberOfPages: db.NewSQLNullInt(note.NumberOfPages),
		PdfContent:    pdfContent,
	})
	if err != nil {
		return nil, err
	}
	noteModel, errLoading := n.LoadNote(noteId.String(), userId)
	if errLoading != nil {
		return nil, errLoading
	}
	return &noteModel, nil
}

// OwnsNote tells whether a piece is in the user's own library.
func (n NoteService) OwnsNote(ctx context.Context, userID, noteID string) (bool, error) {
	return n.Queries.OwnsNote(ctx, db.OwnsNoteParams{ID: noteID, UserIDFk: db.NewSQLNullString(userID)})
}

// UpdateNote changes what is written about a piece; its pages belong to api_go/sheets.
func (n NoteService) UpdateNote(userId string, note models.Note) (models.Note, error) {
	var noteDB, err = n.LoadNote(note.Id, userId)
	if err != nil {
		return models.Note{}, err
	}

	if noteDB.Creator.UserId != userId {
		return models.Note{}, errors.New("not author of note")
	}

	var arrangerIDFk sql.NullString
	if note.Arranger != nil {
		arrangerIDFk = db.NewNullableSQLString(note.Arranger.ID)
	}

	err = n.Queries.UpdateNote(n.Ctx, db.UpdateNoteParams{
		ID:            note.Id,
		Description:   db.NewSQLNullString(note.Description),
		NumberOfPages: db.NewSQLNullInt(note.NumberOfPages),
		Name:          db.NewSQLNullString(note.Name),
		ComposerIDFk:  db.NewNullableSQLString(note.Author.ID),
		ArrangerIDFk:  arrangerIDFk,
	})

	if err != nil {
		return models.Note{}, err
	}
	return note, nil
}

// AutocompleteLocalWorks returns the user's notes whose name contains the
// term. Returns minimal info (id, name, wikidata + genre when present) — the
// frontend only needs enough to recognize an existing entry.
func (n *NoteService) AutocompleteLocalWorks(userId, term string) []dto.AutocompleteWork {
	rows, err := n.Queries.FindElementsByUserAndNameLike(n.Ctx, db.FindElementsByUserAndNameLikeParams{
		UserIDFk: db.NewSQLNullString(userId),
		Term:     term,
	})
	if err != nil {
		return []dto.AutocompleteWork{}
	}
	out := make([]dto.AutocompleteWork, 0, len(rows))
	for _, r := range rows {
		w := dto.AutocompleteWork{
			ID:         r.ID,
			Name:       r.Name.String,
			WikidataID: r.WikidataID.String,
			Genre:      r.Genre.String,
		}
		if r.CompositionYear.Valid {
			v := r.CompositionYear.Int16
			w.CompositionYear = &v
		}
		out = append(out, w)
	}
	return out
}

// CreateNoteFromWikidata persists a new note populated from a WikidataWork.
// Composer is passed in already-resolved (matched / created via ResolveAuthor).
// Arranger is always nil at creation time — the user adds it manually after.
func (n *NoteService) CreateNoteFromWikidata(userId, parentId string, work WikidataWork, composer *models.Author) (models.Note, error) {
	noteId, _ := uuid.NewRandom()
	var composerIdFk sql.NullString
	if composer != nil {
		composerIdFk = db.NewSQLNullString(composer.ID)
	}
	var compYear sql.NullInt16
	if work.Year != nil {
		compYear = sql.NullInt16{Int16: *work.Year, Valid: true}
	}
	// The schema links a single composer, so further composers survive as a
	// note on the work itself (not on the author, whose record is shared
	// across all of their works).
	description := work.Description
	if coNote := coComposerNote(work.CoComposers); coNote != "" {
		if description != "" {
			description += " — " + coNote
		} else {
			description = coNote
		}
	}
	_, err := n.Queries.CreateNoteWithWikidata(context.Background(), db.CreateNoteWithWikidataParams{
		ID:              noteId.String(),
		Description:     db.NewSQLNullString(description),
		Name:            db.NewSQLNullString(work.Name),
		NumberOfPages:   sql.NullInt32{},
		UserIDFk:        db.NewSQLNullString(userId),
		Parent:          db.NewSQLNullString(parentId),
		ComposerIDFk:    composerIdFk,
		ArrangerIDFk:    sql.NullString{},
		WikidataID:      db.NewNullableSQLString(work.WikidataID),
		CompositionYear: compYear,
		Genre:           db.NewSQLNullString(work.Genre),
	})
	if err != nil {
		return models.Note{}, err
	}
	return n.LoadNote(noteId.String(), userId)
}

func coComposerNote(coComposers []WikidataAuthor) string {
	names := make([]string, 0, len(coComposers))
	for _, c := range coComposers {
		if c.Name != "" {
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "Co-composed with " + strings.Join(names, ", ")
}
