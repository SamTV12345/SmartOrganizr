package controllers

import (
	"api_go/controllers/dto"
	identity "api_go/identity/domain"
	users "api_go/identity/services"
	"api_go/kernel"
	"api_go/library/domain"
	"api_go/library/services"
	sheets "api_go/sheets/services"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Library is the HTTP side of somebody's own sheet music.
type Library struct {
	Library   *services.Library
	Authors   *services.Authors
	Concerts  *services.Concerts
	Inventory *services.Inventory
	// Pages keeps a PDF that comes along with a new piece.
	Pages *sheets.Pages
	// Users knows the owner, who is part of every answer.
	Users *users.Users
	// BaseURL is the address of this server for the links it hands out.
	BaseURL string
}

func (h Library) owner(c fiber.Ctx) (dto.User, error) {
	owner, err := h.Users.Get(c.Context(), user(c))
	if errors.Is(err, identity.ErrUserNotFound) {
		return dto.User{UserId: string(user(c))}, nil
	}
	return userDto(owner), err
}

func authorDto(a domain.Author) dto.Author {
	return dto.Author{ID: a.ID, Name: a.Name, ExtraInformation: a.Extra, WikidataID: a.Wikidata, BirthYear: a.Born, DeathYear: a.Died}
}

func folderDto(folder domain.Folder, owner dto.User) dto.Folder {
	return dto.Folder{
		Id: string(folder.ID), Name: folder.Name, Description: folder.Description, CreationDate: folder.CreatedAt, Creator: owner, Type: "folder",
	}
}

func noteDto(view services.View, owner dto.User) dto.Note {
	out := dto.Note{
		Id: string(view.ID), CreationDate: view.CreatedAt, Creator: owner, Description: view.Description, Name: view.Name,
		Author: authorDto(view.ComposedBy), PdfAvailable: view.HasPDF, NumberOfPages: view.Pages, Type: "note",
		WikidataID: view.Wikidata, CompositionYear: view.Year, Genre: view.Genre,
	}
	if view.In != nil {
		in := folderDto(*view.In, owner)
		out.Parent = &in
	}
	if view.ArrangedBy != nil {
		arranger := authorDto(*view.ArrangedBy)
		out.Arranger = &arranger
	}
	return out
}

// sendNotes answers with something that contains pieces or folders and thus the owner.
func (h Library) send(c fiber.Ctx, make func(owner dto.User) any, err error) error {
	if err != nil {
		return problem(c, err)
	}
	owner, err := h.owner(c)
	if err != nil {
		return problem(c, err)
	}
	return c.JSON(make(owner))
}

// SendNote answers with a piece as it is now.
func (h Library) SendNote(c fiber.Ctx, id kernel.NoteID) error {
	view, err := h.Library.Note(c.Context(), user(c), id)
	return h.send(c, func(owner dto.User) any { return noteDto(view, owner) }, err)
}

func folder(c fiber.Ctx) kernel.FolderID { return kernel.FolderID(c.Params("folderId")) }

func newPage(number, total int) dto.Page {
	return dto.Page{Size: domain.PageSize, Number: number, TotalElements: total, TotalPages: (total + domain.PageSize - 1) / domain.PageSize}
}

// GetParentDecks godoc
// @Summary  List all top-level folders for the user
// @Tags     elements
// @Produce  json
// @Success  200  {array}  dto.Folder
// @Router   /v1/elements/parentDecks [get]
func (h Library) GetParentDecks(c fiber.Ctx) error {
	folders, err := h.Library.TopFolders(c.Context(), user(c))
	return h.send(c, foldersOf(folders), err)
}

func foldersOf(folders []domain.Folder) func(dto.User) any {
	return func(owner dto.User) any {
		return each(folders, func(folder domain.Folder) dto.Folder { return folderDto(folder, owner) })
	}
}

// DeleteElement godoc
// @Summary  Delete a folder or note by id
// @Tags     elements
// @Param    elementId  path  string  true  "Element ID"
// @Success  204
// @Router   /v1/elements/{elementId} [delete]
func (h Library) DeleteElement(c fiber.Ctx) error {
	return noContent(c, h.Library.Delete(c.Context(), user(c), c.Params("elementId")))
}

// GetNotes godoc
// @Summary  Paginated list of notes for the current user
// @Tags     elements
// @Produce  json
// @Param    page      query  int     false  "Page index (0-based)"
// @Param    noteName  query  string  false  "Optional name filter"
// @Success  200  {object} dto.PagedNoteRepresentationModelList
// @Router   /v1/elements/notes [get]
func (h Library) GetNotes(c fiber.Ctx) error {
	var page *int
	if number, err := strconv.Atoi(c.Query("page")); err == nil {
		page = &number
	}
	notes, total, err := h.Library.Notes(c.Context(), user(c), c.Query("noteName"), page)
	return h.send(c, func(owner dto.User) any {
		out := dto.PagedNoteRepresentationModelList{Page: newPage(valueOf(page), total)}
		out.Embedded.NoteRepresentationModelList = each(notes, func(view services.View) dto.Note { return noteDto(view, owner) })
		return out
	}, err)
}

// CreateFolder godoc
// @Summary  Create a folder
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    body  body  dto.FolderPostDto  true  "Folder payload"
// @Success  200   {object} dto.Folder
// @Router   /v1/elements/folders [post]
func (h Library) CreateFolder(c fiber.Ctx) error {
	in, err := body[dto.FolderPostDto](c)
	if err != nil {
		return err
	}
	created, parent, err := h.Library.AddFolder(c.Context(), domain.Folder{
		Owner: user(c), Name: in.Name, Description: in.Description, Parent: kernel.FolderID(valueOf(in.ParentId)),
	})
	return h.send(c, func(owner dto.User) any {
		out := folderDto(created, owner)
		if parent != nil {
			in := folderDto(*parent, owner)
			out.Parent = &in
		}
		return out
	}, err)
}

// FindNextChildren godoc
// @Summary  List children (folders + notes) of a folder
// @Tags     elements
// @Produce  json
// @Param    folderId  path  string  true  "Parent folder ID"
// @Success  200  {array}  dto.Note
// @Router   /v1/elements/{folderId}/children [get]
func (h Library) FindNextChildren(c fiber.Ctx) error {
	entries, err := h.Library.Children(c.Context(), user(c), folder(c))
	return h.send(c, func(owner dto.User) any {
		return each(entries, func(entry services.Entry) any {
			if entry.Folder != nil {
				return folderDto(*entry.Folder, owner)
			}
			return noteDto(*entry.Note, owner)
		})
	}, err)
}

// SearchFolders godoc
// @Summary  Search folders (paginated)
// @Tags     elements
// @Produce  json
// @Param    page        query  int     true   "Page index (0-based)"
// @Param    folderName  query  string  false  "Folder name filter"
// @Success  200  {object} dto.PagedFolderRepresentationModelList
// @Router   /v1/elements/folders [get]
func (h Library) SearchFolders(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil {
		return badRequest(errors.New("Invalid page number"))
	}
	folders, total, err := h.Library.SearchFolders(c.Context(), user(c), c.Query("folderName"), page)
	return h.send(c, func(owner dto.User) any {
		out := dto.PagedFolderRepresentationModelList{Page: newPage(page, total)}
		out.Embedded.ElementRepresentationModelList = each(folders, func(folder domain.Folder) dto.Folder { return folderDto(folder, owner) })
		return out
	}, err)
}

// CreateNote godoc
// @Summary  Create a note
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    body  body  dto.NotePostDto  true  "Note payload"
// @Success  200   {object} dto.Note
// @Router   /v1/elements/notes [post]
func (h Library) CreateNote(c fiber.Ctx) error {
	in, err := body[dto.NotePostDto](c)
	if err != nil {
		return err
	}
	view, err := h.Library.AddNote(c.Context(), noteFrom(c, in))
	if err != nil {
		return problem(c, err)
	}
	if in.PdfContent != "" {
		if err := h.Pages.Replace(c.Context(), user(c), view.ID, [][]byte{[]byte(in.PdfContent)}); err != nil {
			return problem(c, err)
		}
	}
	return h.SendNote(c, view.ID)
}

func noteFrom(c fiber.Ctx, in dto.NotePostDto) domain.Note {
	return domain.Note{
		ID: note(c), Owner: user(c), Folder: kernel.FolderID(in.ParentId), Name: in.Name, Description: in.Description,
		Composer: in.AuthorId, Arranger: in.ArrangerId, Pages: in.NumberOfPages,
	}
}

// UpdateFolder godoc
// @Summary  Update a folder
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    folderId  path  string                true  "Folder ID"
// @Param    body      body  dto.FolderPatchDto    true  "Patch payload"
// @Success  200       {object} dto.Folder
// @Router   /v1/elements/folders/{folderId} [patch]
func (h Library) UpdateFolder(c fiber.Ctx) error {
	in, err := body[dto.FolderPatchDto](c)
	if err != nil {
		return err
	}
	changed, err := h.Library.ChangeFolder(c.Context(), domain.Folder{
		ID: folder(c), Owner: user(c), Name: in.Name, Description: in.Description, Parent: kernel.FolderID(in.ParentId),
	})
	return h.send(c, func(owner dto.User) any { return folderDto(changed, owner) }, err)
}

// UpdateNote godoc
// @Summary  Update a note
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    noteId  path  string             true  "Note ID"
// @Param    body    body  dto.NotePostDto    true  "Note payload"
// @Success  200     {object} dto.Note
// @Router   /v1/elements/notes/{noteId} [patch]
func (h Library) UpdateNote(c fiber.Ctx) error {
	in, err := body[dto.NotePostDto](c)
	if err != nil {
		return err
	}
	view, err := h.Library.ChangeNote(c.Context(), noteFrom(c, in))
	return h.send(c, func(owner dto.User) any { return noteDto(view, owner) }, err)
}

// GetParentOfNote godoc
// @Summary  Get the parent folder ID of a note
// @Tags     elements
// @Produce  plain
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {string} string
// @Router   /v1/elements/{noteId}/parent [get]
func (h Library) GetParentOfNote(c fiber.Ctx) error {
	view, err := h.Library.Note(c.Context(), user(c), note(c))
	if err != nil {
		return problem(c, err)
	}
	return c.SendString(string(view.Folder))
}

// ExportPDFFromNotes godoc
// @Summary  Generate a combined PDF for all notes in a folder
// @Tags     elements
// @Produce  application/pdf
// @Param    folderId  path  string  true  "Folder ID"
// @Success  200       {file} file
// @Router   /v1/elements/{folderId}/export [get]
func (h Library) ExportPDFFromNotes(c fiber.Ctx) error {
	pdf, err := h.Library.Export(c.Context(), user(c), folder(c))
	if err != nil {
		return problem(c, err)
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", `inline; filename="folder.pdf"`)
	return c.Send(pdf)
}

// GetNodeByID godoc
// @Summary  Get a note plus prev/next siblings
// @Tags     elements
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {object} dto.NoteDetailResponse
// @Router   /v1/elements/notes/{noteId} [get]
func (h Library) GetNodeByID(c fiber.Ctx) error {
	opened, err := h.Library.Open(c.Context(), user(c), note(c))
	return h.send(c, func(owner dto.User) any {
		optional := func(view *services.View) *dto.Note {
			if view == nil {
				return nil
			}
			out := noteDto(*view, owner)
			return &out
		}
		return dto.NoteDetailResponse{
			Index: opened.Index, CurrentNote: optional(&opened.Note), PreviousNote: optional(opened.Previous), NextNote: optional(opened.Next),
		}
	}, err)
}

// MoveToFolder godoc
// @Summary  Move an element to a different parent
// @Tags     elements
// @Param    firstElement  path  string  true  "Element ID to move"
// @Param    lastElement   path  string  true  "Target parent ID"
// @Success  204
// @Router   /v1/elements/{firstElement}/{lastElement} [patch]
func (h Library) MoveToFolder(c fiber.Ctx) error {
	return noContent(c, h.Library.Move(c.Context(), user(c), c.Params("firstElement"), kernel.FolderID(c.Params("lastElement"))))
}

// GetOfflineData godoc
// @Summary  Bulk download of all folders, authors and notes for offline use (metadata only)
// @Tags     users
// @Produce  json
// @Success  200  {object} dto.OfflineDataResponse
// @Router   /v1/users/offline [get]
func (h Library) GetOfflineData(c fiber.Ctx) error {
	authors, err := h.Authors.All(c.Context(), user(c))
	if err != nil {
		return problem(c, err)
	}
	folders, err := h.Library.Folders(c.Context(), user(c))
	if err != nil {
		return problem(c, err)
	}
	notes, _, err := h.Library.Notes(c.Context(), user(c), "", nil)
	return h.send(c, func(owner dto.User) any {
		return dto.OfflineDataResponse{
			Authors: each(authors, authorDto),
			Folders: each(folders, func(folder domain.Folder) dto.Folder { return folderDto(folder, owner) }),
			Notes:   each(notes, func(view services.View) dto.Note { return noteDto(view, owner) }),
		}
	}, err)
}

// GetAuthors godoc
// @Summary  List authors for the current user
// @Tags     authors
// @Produce  json
// @Param    page  query  int     true   "Page index (0-based)"
// @Param    name  query  string  false  "Optional name filter"
// @Success  200   {object}  dto.PagedAuthorRepresentationModelList
// @Failure  400   {object}  map[string]string
// @Router   /v1/authors [get]
func (h Library) GetAuthors(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil {
		return badRequest(errors.New("Invalid page number"))
	}
	authors, total, err := h.Authors.Search(c.Context(), user(c), c.Query("name"), page)
	out := dto.PagedAuthorRepresentationModelList{Page: newPage(page, total)}
	out.Embedded.AuthorRepresentationModelList = each(authors, authorDto)
	return answer(c, out, err)
}

// UpdateAuthor godoc
// @Summary  Update an author
// @Tags     authors
// @Accept   json
// @Produce  json
// @Param    authorId  path  string                   true  "Author ID"
// @Param    body      body  dto.AuthorPatchDto       true  "Author patch payload"
// @Success  200       {object}  dto.Author
// @Router   /v1/authors/{authorId} [patch]
func (h Library) UpdateAuthor(c fiber.Ctx) error {
	in, err := body[dto.AuthorPatchDto](c)
	if err != nil {
		return err
	}
	changed, err := h.Authors.Change(c.Context(), user(c), domain.Author{
		ID: c.Params("authorId"), Name: in.Name, Extra: in.ExtraInformation, Wikidata: in.WikidataID, Born: in.BirthYear, Died: in.DeathYear,
	})
	return answer(c, authorDto(changed), err)
}

// DeleteAuthor godoc
// @Summary  Delete an author
// @Tags     authors
// @Param    authorId  path  string  true  "Author ID"
// @Success  204
// @Failure  404       {object}  map[string]string
// @Router   /v1/authors/{authorId} [delete]
func (h Library) DeleteAuthor(c fiber.Ctx) error {
	return noContent(c, h.Authors.Delete(c.Context(), user(c), c.Params("authorId")))
}

// CreateAuthor godoc
// @Summary  Create an author
// @Tags     authors
// @Accept   json
// @Produce  json
// @Param    body  body  dto.AuthorCreateDto  true  "New author payload"
// @Success  200   {object}  dto.Author
// @Router   /v1/authors [post]
func (h Library) CreateAuthor(c fiber.Ctx) error {
	in, err := body[dto.AuthorCreateDto](c)
	if err != nil {
		return err
	}
	created, err := h.Authors.Add(c.Context(), user(c), domain.Author{
		Name: in.Name, Extra: in.ExtraInformation, Wikidata: in.WikidataID, Born: in.BirthYear, Died: in.DeathYear,
	})
	return answer(c, authorDto(created), err)
}

// GetNotesOfAuthor godoc
// @Summary  List notes belonging to an author
// @Tags     authors
// @Produce  json
// @Param    authorId  path  string  true  "Author ID"
// @Success  200       {array}  dto.Note
// @Router   /v1/authors/{authorId}/notes [get]
func (h Library) GetNotesOfAuthor(c fiber.Ctx) error {
	notes, err := h.Authors.Notes(c.Context(), user(c), c.Params("authorId"))
	return h.send(c, func(owner dto.User) any {
		return each(notes, func(view services.View) dto.Note { return noteDto(view, owner) })
	}, err)
}

// GetWorksAutocomplete godoc
// @Summary  Autocomplete suggestions for works (local + Wikidata)
// @Tags     autocomplete
// @Produce  json
// @Param    q  query  string  true  "Search term (min 2 chars)"
// @Success  200  {object}  dto.AutocompleteWorksResponse
// @Router   /v1/autocomplete/works [get]
func (h Library) GetWorksAutocomplete(c fiber.Ctx) error {
	own, others, err := h.Authors.SuggestWorks(c.Context(), user(c), c.Query("q"))
	return answer(c, dto.AutocompleteWorksResponse{
		Local: each(own, func(n domain.Note) dto.AutocompleteWork {
			return dto.AutocompleteWork{ID: string(n.ID), Name: n.Name, WikidataID: n.Wikidata, Genre: n.Genre, CompositionYear: n.Year}
		}),
		External: each(others, func(w domain.Work) dto.AutocompleteWork {
			out := dto.AutocompleteWork{WikidataID: w.ID, Name: w.Name, Description: w.Description, CompositionYear: w.Year, Genre: w.Genre}
			if w.Composer != nil {
				composer := suggestedDto(*w.Composer)
				out.Composer = &composer
			}
			return out
		}),
	}, err)
}

func suggestedDto(a domain.Author) dto.AutocompleteAuthor {
	return dto.AutocompleteAuthor{ID: a.ID, WikidataID: a.Wikidata, Name: a.Name, Description: a.Description, BirthYear: a.Born, DeathYear: a.Died}
}

// GetAuthorsAutocomplete godoc
// @Summary  Autocomplete suggestions for authors (local + Wikidata)
// @Tags     autocomplete
// @Produce  json
// @Param    q  query  string  true  "Search term (min 2 chars)"
// @Success  200  {object}  dto.AutocompleteAuthorsResponse
// @Router   /v1/autocomplete/authors [get]
func (h Library) GetAuthorsAutocomplete(c fiber.Ctx) error {
	own, others, err := h.Authors.SuggestAuthors(c.Context(), user(c), c.Query("q"))
	return answer(c, dto.AutocompleteAuthorsResponse{Local: each(own, suggestedDto), External: each(others, suggestedDto)}, err)
}

// PostWorkFromWikidata godoc
// @Summary  Create a note (work) from a Wikidata entry
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    body  body  dto.WorkFromWikidataRequest  true  "Wikidata source + parent folder"
// @Success  200   {object}  dto.Note
// @Failure  409   {object}  dto.WorkFromWikidataConflictResponse
// @Failure  502   {object}  map[string]string
// @Router   /v1/works/from-wikidata [post]
func (h Library) PostWorkFromWikidata(c fiber.Ctx) error {
	in, err := body[dto.WorkFromWikidataRequest](c)
	if err != nil {
		return err
	}
	view, err := h.Authors.Import(c.Context(), user(c), in.WikidataID, kernel.FolderID(in.ParentID), in.ForceNewAuthor)
	if same, ok := errors.AsType[domain.SameName](err); ok {
		return c.Status(fiber.StatusConflict).JSON(dto.WorkFromWikidataConflictResponse{
			Incoming: suggestedDto(same.Incoming), Candidates: each(same.Candidates, suggestedDto),
		})
	}
	return h.send(c, func(owner dto.User) any { return noteDto(view, owner) }, err)
}

// GetConcertsOfUser godoc
// @Summary  List concerts for the current user (without their note program)
// @Tags     concerts
// @Produce  json
// @Success  200  {array}  dto.ConcertDto
// @Router   /v1/concerts [get]
func (h Library) GetConcertsOfUser(c fiber.Ctx) error {
	concerts, err := h.Concerts.List(c.Context(), user(c))
	return answer(c, each(concerts, concertDto), err)
}

func concertDto(concert domain.Concert) dto.ConcertDto {
	return dto.ConcertDto{
		Id: concert.ID, Title: concert.Title, Description: concert.Description, Hints: concert.Hints, Location: concert.Location, DueDate: concert.Due,
	}
}

func (h Library) sendProgram(c fiber.Ctx, program services.Program, err error) error {
	return h.send(c, func(owner dto.User) any {
		out := concertDto(program.Concert)
		for i, piece := range program.Pieces {
			out.NoteInConcerts = append(out.NoteInConcerts, dto.NoteInConcertDto{NoteInConcert: noteDto(piece, owner), PlaceInConcert: int32(i + 1)})
		}
		return out
	}, err)
}

func concertFrom(c fiber.Ctx) (domain.Concert, error) {
	in, err := body[dto.ConcertPostDto](c)
	return domain.Concert{
		ID: c.Params("concertId"), Owner: user(c), Title: in.Title, Description: in.Description, Location: in.Location, Hints: in.Hints, Due: in.DueDate,
		Program: each(in.NoteIds, func(id string) kernel.NoteID { return kernel.NoteID(id) }),
	}, err
}

// CreateConcert godoc
// @Summary  Create a new concert, optionally with an ordered list of note ids
// @Tags     concerts
// @Accept   json
// @Produce  json
// @Param    body  body  dto.ConcertPostDto  true  "Concert payload"
// @Success  200   {object} dto.ConcertDto
// @Router   /v1/concerts [post]
func (h Library) CreateConcert(c fiber.Ctx) error {
	concert, err := concertFrom(c)
	if err != nil {
		return err
	}
	program, err := h.Concerts.Create(c.Context(), concert)
	return h.sendProgram(c, program, err)
}

// GetConcert godoc
// @Summary  Get a single concert including its ordered note program
// @Tags     concerts
// @Produce  json
// @Param    concertId  path  string  true  "Concert ID"
// @Success  200        {object} dto.ConcertDto
// @Router   /v1/concerts/{concertId} [get]
func (h Library) GetConcert(c fiber.Ctx) error {
	program, err := h.Concerts.Get(c.Context(), user(c), c.Params("concertId"))
	return h.sendProgram(c, program, err)
}

// UpdateConcert godoc
// @Summary  Update a concert and replace its ordered note program
// @Tags     concerts
// @Accept   json
// @Produce  json
// @Param    concertId  path  string              true  "Concert ID"
// @Param    body       body  dto.ConcertPostDto  true  "Concert payload incl. the complete ordered note id list"
// @Success  200        {object} dto.ConcertDto
// @Router   /v1/concerts/{concertId} [put]
func (h Library) UpdateConcert(c fiber.Ctx) error {
	concert, err := concertFrom(c)
	if err != nil {
		return err
	}
	program, err := h.Concerts.Change(c.Context(), concert)
	return h.sendProgram(c, program, err)
}

// DeleteConcert godoc
// @Summary  Delete a concert
// @Tags     concerts
// @Param    concertId  path  string  true  "Concert ID"
// @Success  204
// @Router   /v1/concerts/{concertId} [delete]
func (h Library) DeleteConcert(c fiber.Ctx) error {
	return noContent(c, h.Concerts.Delete(c.Context(), user(c), c.Params("concertId")))
}

// PostInventoryIdentify godoc
// @Summary  Match a photographed first page against the user's notes
// @Tags     inventory
// @Accept   json
// @Produce  json
// @Param    body  body  dto.InventoryIdentifyRequest  true  "OCR text and optional image for the AI fallback"
// @Success  200   {array}  dto.IdentifyCandidate
// @Router   /v1/inventory/identify [post]
func (h Library) PostInventoryIdentify(c fiber.Ctx) error {
	in, err := body[dto.InventoryIdentifyRequest](c)
	if err != nil {
		return err
	}
	image := in.ImageBase64
	if _, data, found := strings.Cut(image, "base64,"); found {
		image = data
	}
	candidates, err := h.Inventory.Identify(c.Context(), user(c), in.OcrText, image, in.MimeType)
	return answer(c, each(candidates, func(found domain.Candidate) dto.IdentifyCandidate {
		return dto.IdentifyCandidate{
			NoteID: string(found.Note.ID), Name: found.Note.Name, InventoryNo: found.Note.Number, NumberOfPages: positive(found.Note.Pages),
			FolderID: string(found.Note.Folder), Confidence: found.Confidence, MatchedVia: string(found.Via),
		}
	}), err)
}

func positive(number int) *int {
	if number <= 0 {
		return nil
	}
	return &number
}

// PostInventorySweep godoc
// @Summary  Start an inventory sweep for a folder (Mappe)
// @Tags     inventory
// @Accept   json
// @Produce  json
// @Param    body  body  dto.InventorySweepCreateRequest  true  "Folder to sweep"
// @Success  200   {object}  dto.InventorySweepCreatedResponse
// @Router   /v1/inventory/sweeps [post]
func (h Library) PostInventorySweep(c fiber.Ctx) error {
	in, err := body[dto.InventorySweepCreateRequest](c)
	if err != nil {
		return err
	}
	id, err := h.Inventory.Start(c.Context(), user(c), kernel.FolderID(in.FolderID))
	return answer(c, dto.InventorySweepCreatedResponse{SweepID: id}, err)
}

// PostInventorySighting godoc
// @Summary  Record a sighted note in a running sweep (assigns the inventory number)
// @Tags     inventory
// @Accept   json
// @Produce  json
// @Param    sweepId  path  string                        true  "Sweep ID"
// @Param    body     body  dto.InventorySightingRequest  true  "Sighting payload"
// @Success  200      {object}  dto.SightingResult
// @Router   /v1/inventory/sweeps/{sweepId}/sightings [post]
func (h Library) PostInventorySighting(c fiber.Ctx) error {
	in, err := body[dto.InventorySightingRequest](c)
	if err != nil {
		return err
	}
	sighted, err := h.Inventory.Sight(c.Context(), user(c), c.Params("sweepId"), domain.Sighting{
		Note: kernel.NoteID(in.NoteID), Via: domain.NewVia(in.MatchedVia), Confidence: in.Confidence, Incomplete: in.Incomplete,
	})
	return answer(c, dto.SightingResult{AlreadySighted: sighted.Before, InventoryNo: sighted.Number, NoteName: sighted.Note.Name}, err)
}

// PostInventorySweepComplete godoc
// @Summary  Complete a sweep and get the reconciliation report
// @Tags     inventory
// @Produce  json
// @Param    sweepId  path  string  true  "Sweep ID"
// @Success  200      {object}  dto.SweepReport
// @Router   /v1/inventory/sweeps/{sweepId}/complete [post]
func (h Library) PostInventorySweepComplete(c fiber.Ctx) error {
	report, err := h.Inventory.Complete(c.Context(), user(c), c.Params("sweepId"))
	return answer(c, reportDto(report), err)
}

func reportDto(report services.SweepReport) dto.SweepReport {
	entry := func(note domain.Note) dto.ReportEntry {
		return dto.ReportEntry{NoteID: string(note.ID), Name: note.Name, InventoryNo: note.Number, Incomplete: report.Incomplete[note.ID]}
	}
	out := dto.SweepReport{
		Present: each(report.Present, entry), Incomplete: []dto.ReportEntry{},
		NewHere: each(report.NewHere, func(note domain.Note) dto.ReportEntry {
			moved := entry(note)
			moved.PreviousFolder = report.Folders[note.Folder]
			return moved
		}),
		Missing: each(report.Missing, func(note domain.Note) dto.ReportEntry {
			missing := entry(note)
			if seen, ok := report.Seen[note.ID]; ok {
				missing.LastSeenAt, missing.LastSeenFolder = seen.At.Format(time.RFC3339), seen.FolderName
			}
			return missing
		}),
	}
	for _, found := range [][]dto.ReportEntry{out.Present, out.NewHere} {
		for _, entry := range found {
			if entry.Incomplete {
				out.Incomplete = append(out.Incomplete, entry)
			}
		}
	}
	return out
}

// DeleteInventorySweep godoc
// @Summary  Cancel an unfinished sweep
// @Tags     inventory
// @Param    sweepId  path  string  true  "Sweep ID"
// @Success  204
// @Failure  404  {object}  dto.Error  "unknown or foreign sweep"
// @Failure  409  {object}  dto.Error  "sweep is already completed"
// @Router   /v1/inventory/sweeps/{sweepId} [delete]
func (h Library) DeleteInventorySweep(c fiber.Ctx) error {
	return noContent(c, h.Inventory.Cancel(c.Context(), user(c), c.Params("sweepId")))
}

// GetInventorySweeps godoc
// @Summary  List the caller's recent completed sweeps
// @Tags     inventory
// @Produce  json
// @Param    limit  query  int  false  "Maximum number of sweeps (default 20)"
// @Success  200    {array}  dto.SweepHistoryEntry
// @Router   /v1/inventory/sweeps [get]
func (h Library) GetInventorySweeps(c fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit"))
	sweeps, err := h.Inventory.History(c.Context(), user(c), limit)
	return answer(c, each(sweeps, func(sweep domain.Sweep) dto.SweepHistoryEntry {
		return dto.SweepHistoryEntry{
			SweepID: sweep.ID, FolderID: string(sweep.Folder), FolderName: sweep.FolderName, CompletedAt: optionalTime(sweep.CompletedAt),
			SightingCount: len(sweep.Sightings),
		}
	}), err)
}

// GetInventorySweepDetail godoc
// @Summary  Sightings recorded by one sweep
// @Tags     inventory
// @Produce  json
// @Param    sweepId  path  string  true  "Sweep ID"
// @Success  200      {object}  dto.SweepDetail
// @Failure  404      {object}  dto.Error  "unknown or foreign sweep"
// @Router   /v1/inventory/sweeps/{sweepId} [get]
func (h Library) GetInventorySweepDetail(c fiber.Ctx) error {
	past, err := h.Inventory.Past(c.Context(), user(c), c.Params("sweepId"))
	return answer(c, dto.SweepDetail{
		SweepID: past.ID, FolderID: string(past.Folder), FolderName: past.FolderName, CompletedAt: optionalTime(past.CompletedAt),
		Sightings: each(past.Sightings, func(sighting domain.Sighting) dto.SweepSighting {
			found := past.Notes[sighting.Note]
			return dto.SweepSighting{
				NoteID: string(sighting.Note), Name: found.Name, MatchedVia: string(sighting.Via), InventoryNo: found.Number, Incomplete: sighting.Incomplete,
			}
		}),
	}, err)
}

// PostInventoryApplyMoves godoc
// @Summary  Move sighted notes into the swept folder
// @Tags     inventory
// @Accept   json
// @Param    sweepId  path  string                          true  "Sweep ID"
// @Param    body     body  dto.InventoryApplyMovesRequest  true  "Notes to move"
// @Success  204
// @Router   /v1/inventory/sweeps/{sweepId}/apply-moves [post]
func (h Library) PostInventoryApplyMoves(c fiber.Ctx) error {
	in, err := body[dto.InventoryApplyMovesRequest](c)
	if err != nil {
		return err
	}
	notes := each(in.NoteIDs, func(id string) kernel.NoteID { return kernel.NoteID(id) })
	return noContent(c, h.Inventory.Move(c.Context(), user(c), c.Params("sweepId"), notes))
}

// PutMappeTag godoc
// @Summary  Bind (or rotate) the NFC/QR tag of a folder
// @Tags     inventory
// @Produce  json
// @Param    folderId  path  string  true  "Folder ID"
// @Success  200       {object}  dto.MappeTagResponse
// @Router   /v1/inventory/folders/{folderId}/tag [put]
func (h Library) PutMappeTag(c fiber.Ctx) error {
	tag, err := h.Inventory.Tag(c.Context(), user(c), folder(c))
	return answer(c, dto.MappeTagResponse{TagID: tag, URL: strings.TrimSuffix(h.BaseURL, "/") + "/ui/inventory?tag=" + tag}, err)
}

// GetMappeTag godoc
// @Summary  Resolve a scanned tag to its folder
// @Tags     inventory
// @Produce  json
// @Param    tagId  path  string  true  "Tag ID"
// @Success  200    {object}  dto.ResolvedTag
// @Router   /v1/inventory/tags/{tagId} [get]
func (h Library) GetMappeTag(c fiber.Ctx) error {
	found, err := h.Inventory.ByTag(c.Context(), user(c), c.Params("tagId"))
	return answer(c, dto.ResolvedTag{FolderID: string(found.ID), FolderName: found.Name}, err)
}

// GetInventoryLookup godoc
// @Summary  Resolve a stamped inventory number (orphan page) to its piece and Mappe
// @Tags     inventory
// @Produce  json
// @Param    no  query  int  true  "Stamped inventory number"
// @Success  200  {object}  dto.InventoryLookup
// @Router   /v1/inventory/lookup [get]
func (h Library) GetInventoryLookup(c fiber.Ctx) error {
	number, err := strconv.Atoi(c.Query("no"))
	if err != nil || number <= 0 {
		return badRequest(errors.New("no must be a positive number"))
	}
	found, err := h.Inventory.ByNumber(c.Context(), user(c), number)
	out := traceDto(found)
	if found.Home != nil {
		out.FolderID, out.FolderName = string(found.Home.ID), found.Home.Name
	}
	return answer(c, out, err)
}

func traceDto(found services.Found) dto.InventoryLookup {
	out := dto.InventoryLookup{NoteID: string(found.Note.ID), Name: found.Note.Name, InventoryNo: found.Note.Number}
	if found.Seen != nil {
		at := found.Seen.At.Format(time.RFC3339)
		out.LastSeenAt, out.LastSeenFolder = &at, found.Seen.FolderName
	}
	return out
}

// PostInventoryNumber godoc
// @Summary  Assign the next free inventory number to a note (idempotent)
// @Tags     inventory
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {object}  map[string]int
// @Router   /v1/inventory/notes/{noteId}/number [post]
func (h Library) PostInventoryNumber(c fiber.Ctx) error {
	number, err := h.Inventory.Number(c.Context(), user(c), note(c))
	return answer(c, fiber.Map{"inventoryNo": number}, err)
}

// GetInventoryAttention godoc
// @Summary  Notes missing from or incomplete in their folder's latest completed sweep
// @Tags     inventory
// @Produce  json
// @Success  200  {object}  dto.InventoryAttention
// @Router   /v1/inventory/attention [get]
func (h Library) GetInventoryAttention(c fiber.Ctx) error {
	attention, err := h.Inventory.Attention(c.Context(), user(c))
	lost := func(l services.Lost) dto.AttentionEntry {
		out := dto.AttentionEntry{
			NoteID: string(l.Note.ID), Name: l.Note.Name, InventoryNo: l.Note.Number, FolderID: string(l.Folder.Folder), FolderName: l.Folder.FolderName,
		}
		if l.Seen != nil {
			out.LastSeenAt, out.LastSeenFolder = l.Seen.At.Format(time.RFC3339), l.Seen.FolderName
		}
		return out
	}
	return answer(c, dto.InventoryAttention{Missing: each(attention.Missing, lost), Incomplete: each(attention.Incomplete, lost)}, err)
}

// GetInventoryLastSeen godoc
// @Summary  Last completed-sweep sighting of a note
// @Tags     inventory
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {object}  dto.InventoryLookup
// @Router   /v1/inventory/notes/{noteId}/last-seen [get]
func (h Library) GetInventoryLastSeen(c fiber.Ctx) error {
	found, err := h.Inventory.Trace(c.Context(), user(c), note(c))
	out := traceDto(found)
	if found.Seen != nil {
		out.FolderID = string(found.Seen.Folder)
	}
	return answer(c, out, err)
}
