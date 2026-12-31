package controllers

import (
	"api_go/controllers/dto"
	"api_go/kernel"
	"api_go/sheets/domain"
	"api_go/sheets/services"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Sheets is the HTTP side of the sheets context: it takes requests apart, calls one use
// case and puts the answer into JSON. Rules do not belong here.
type Sheets struct {
	Notes    *services.Notes
	Pages    *services.Pages
	Drawings *services.Drawings
	Tempos   *services.Tempos
	Views    *services.Views
	Text     *services.Text
	// SendNote answers with the whole piece after its pages changed.
	SendNote func(c fiber.Ctx, id kernel.NoteID) error
}

func note(c fiber.Ctx) kernel.NoteID { return kernel.NoteID(c.Params("noteId")) }

func clubPart(c fiber.Ctx) services.ClubPart {
	return services.ClubPart{Club: kernel.ClubID(c.Params("clubId")), Score: kernel.ScoreID(c.Params("scoreId")), Part: kernel.PartID(c.Params("partId"))}
}

// uploadedFiles returns the files of a form in the order they were sent.
func uploadedFiles(c fiber.Ctx) ([][]byte, error) {
	if !strings.HasPrefix(c.Get(fiber.HeaderContentType), fiber.MIMEMultipartForm) {
		return nil, nil
	}
	form, err := c.MultipartForm()
	if err != nil {
		return nil, badRequest(err)
	}
	files := make([][]byte, 0, len(form.File["files"]))
	for _, header := range form.File["files"] {
		data, err := readUpload(header)
		if err != nil {
			return nil, badRequest(err)
		}
		files = append(files, data)
	}
	return files, nil
}

func readUpload(header *multipart.FileHeader) ([]byte, error) {
	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// ---- notes read from sheets

// findSheet checks whether the user may do something with a sheet.
type findSheet func(c fiber.Ctx) (domain.Sheet, error)

func (h Sheets) ownNote(c fiber.Ctx) (domain.Sheet, error) {
	return h.Notes.OfNote(c.Context(), user(c), note(c))
}

func (h Sheets) part(c fiber.Ctx) (domain.Sheet, error) {
	return h.Notes.OfPart(c.Context(), user(c), clubPart(c))
}

func (h Sheets) partToChange(c fiber.Ctx) (domain.Sheet, error) {
	return h.Notes.OfPartToChange(c.Context(), user(c), clubPart(c))
}

// GetNoteScore godoc
// @Summary  Recognized notes of a piece as MusicXML, with the status of the recognition
// @Tags     elements
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200  {object}  dto.NoteScoreDto
// @Router   /v1/elements/notes/{noteId}/score [get]
func (h Sheets) GetNoteScore(c fiber.Ctx) error { return h.getNotes(c, h.ownNote) }

// GetPartScore godoc
// @Summary  Recognized notes of a club part (any member)
// @Tags     club-scores
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Success  200  {object}  dto.NoteScoreDto
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId}/notes [get]
func (h Sheets) GetPartScore(c fiber.Ctx) error { return h.getNotes(c, h.part) }

func (h Sheets) getNotes(c fiber.Ctx, find findSheet) error {
	sheet, err := find(c)
	if err != nil {
		return problem(c, err)
	}
	notes, err := h.Notes.Get(c.Context(), sheet)
	if err != nil {
		return problem(c, err)
	}
	out := dto.NoteScoreDto{
		Available: h.Notes.Available(), Status: string(notes.Status), Error: string(notes.Failure), MusicXML: string(notes.MusicXML),
	}
	if notes.Status != domain.NeverRead {
		out.UpdatedAt = &notes.ChangedAt
	}
	return c.JSON(out)
}

// PostNoteScore godoc
// @Summary  Start reading the notes from photos; a piece without pages keeps them as its pages
// @Tags     elements
// @Accept   mpfd
// @Param    noteId  path      string  true   "Note ID"
// @Param    files   formData  file    true   "Pages in order (JPEG or PNG)"
// @Success  202
// @Router   /v1/elements/notes/{noteId}/score [post]
func (h Sheets) PostNoteScore(c fiber.Ctx) error {
	return h.readNotes(c, h.ownNote, func(files [][]byte) error { return h.Pages.AddFirst(c.Context(), user(c), note(c), files) })
}

// PostPartScore godoc
// @Summary  Start reading the notes of a club part (managers)
// @Tags     club-scores
// @Accept   mpfd
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Param    files    formData  file  true  "Pages in order (JPEG or PNG)"
// @Success  202
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId}/notes [post]
func (h Sheets) PostPartScore(c fiber.Ctx) error {
	return h.readNotes(c, h.partToChange, func([][]byte) error { return nil }) // a part always has its PDF
}

func (h Sheets) readNotes(c fiber.Ctx, find findSheet, keep func(files [][]byte) error) error {
	sheet, err := find(c)
	if err != nil {
		return problem(c, err)
	}
	files, err := uploadedFiles(c)
	if err != nil {
		return err
	}
	if err := h.Notes.Read(c.Context(), sheet, files); err != nil {
		return problem(c, err)
	}
	if err := keep(files); err != nil {
		return problem(c, err)
	}
	return c.SendStatus(fiber.StatusAccepted)
}

// PutNoteScore godoc
// @Summary  Replace the recognized notes of a piece with a corrected version
// @Tags     elements
// @Accept   json
// @Param    noteId  path  string                 true  "Note ID"
// @Param    score   body  dto.NoteScorePutDto    true  "Corrected MusicXML"
// @Success  204
// @Router   /v1/elements/notes/{noteId}/score [put]
func (h Sheets) PutNoteScore(c fiber.Ctx) error { return h.correctNotes(c, h.ownNote) }

// PutPartScore godoc
// @Summary  Replace the recognized notes of a club part with a corrected version (managers)
// @Tags     club-scores
// @Accept   json
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Param    score    body  dto.NoteScorePutDto  true  "Corrected MusicXML"
// @Success  204
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId}/notes [put]
func (h Sheets) PutPartScore(c fiber.Ctx) error { return h.correctNotes(c, h.partToChange) }

func (h Sheets) correctNotes(c fiber.Ctx, find findSheet) error {
	sheet, err := find(c)
	if err != nil {
		return problem(c, err)
	}
	var body dto.NoteScorePutDto
	if err := c.Bind().Body(&body); err != nil {
		return badRequest(err)
	}
	return noContent(c, h.Notes.Correct(c.Context(), sheet, body.MusicXML))
}

// DeleteNoteScore godoc
// @Summary  Remove the recognized notes of a piece
// @Tags     elements
// @Param    noteId  path  string  true  "Note ID"
// @Success  204
// @Router   /v1/elements/notes/{noteId}/score [delete]
func (h Sheets) DeleteNoteScore(c fiber.Ctx) error { return h.removeNotes(c, h.ownNote) }

// DeletePartScore godoc
// @Summary  Remove the recognized notes of a club part (managers)
// @Tags     club-scores
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId}/notes [delete]
func (h Sheets) DeletePartScore(c fiber.Ctx) error { return h.removeNotes(c, h.partToChange) }

func (h Sheets) removeNotes(c fiber.Ctx, find findSheet) error {
	sheet, err := find(c)
	if err != nil {
		return problem(c, err)
	}
	return noContent(c, h.Notes.Remove(c.Context(), sheet))
}

// ---- pages of pieces

// GetNoteasPDF godoc
// @Summary  Download the PDF attached to a note
// @Tags     elements
// @Produce  application/pdf
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {file} file
// @Router   /v1/elements/{noteId}/pdf [get]
func (h Sheets) GetNoteasPDF(c fiber.Ctx) error {
	pdf, err := h.Pages.PDF(c.Context(), user(c), note(c))
	if err != nil {
		return problem(c, err)
	}
	c.Type("pdf")
	return c.Send(pdf)
}

// UpdatePDFOfNote godoc
// @Summary  Replace the PDF for a note (raw body)
// @Tags     elements
// @Accept   application/pdf
// @Produce  json
// @Param    noteId  path  string  true  "Note ID"
// @Success  200     {object} dto.Note
// @Router   /v1/elements/{noteId}/pdf [post]
func (h Sheets) UpdatePDFOfNote(c fiber.Ctx) error {
	return h.sendNote(c, h.Pages.Replace(c.Context(), user(c), note(c), [][]byte{c.Body()}))
}

// PostNotePages godoc
// @Summary  Add pages to a piece: photos and PDFs, in order
// @Tags     elements
// @Accept   mpfd
// @Produce  json
// @Param    noteId   path      string  true   "Note ID"
// @Param    files    formData  file    true   "PDF, JPEG or PNG"
// @Param    replace  query     bool    false  "Replace the present pages"
// @Success  200  {object}  dto.Note
// @Router   /v1/elements/notes/{noteId}/pages [post]
func (h Sheets) PostNotePages(c fiber.Ctx) error {
	files, err := uploadedFiles(c)
	if err != nil {
		return err
	}
	put := h.Pages.Add
	if c.Query("replace") == "true" {
		put = h.Pages.Replace
	}
	return h.sendNote(c, put(c.Context(), user(c), note(c), files))
}

// PutNotePages godoc
// @Summary  Put the pages of a piece in another order; pages left out are removed
// @Tags     elements
// @Accept   json
// @Produce  json
// @Param    noteId  path  string            true  "Note ID"
// @Param    body    body  dto.PageOrderDto  true  "Pages, counted from 1"
// @Success  200  {object}  dto.Note
// @Router   /v1/elements/notes/{noteId}/pages [put]
func (h Sheets) PutNotePages(c fiber.Ctx) error {
	var body dto.PageOrderDto
	if err := c.Bind().Body(&body); err != nil || body.Order == nil {
		return fiber.NewError(fiber.StatusBadRequest, "order is required")
	}
	return h.sendNote(c, h.Pages.Arrange(c.Context(), user(c), note(c), body.Order))
}

// sendNote answers a change of the pages with the piece as it is now.
func (h Sheets) sendNote(c fiber.Ctx, err error) error {
	if err != nil {
		return problem(c, err)
	}
	return h.SendNote(c, note(c))
}

// ---- what players keep about their sheet music

// GetSheetAnnotations godoc
// @Summary  Get the caller's annotations for a PDF (all pages)
// @Tags     annotations
// @Produce  json
// @Param    key  query  string  true  "PDF key: note id or part:<club>:<score>:<part>"
// @Success  200  {object}  dto.SheetAnnotationsDto
// @Router   /v1/annotations [get]
func (h Sheets) GetSheetAnnotations(c fiber.Ctx) error {
	key, err := domain.NewKey(c.Query("key"))
	if err != nil {
		return problem(c, err)
	}
	drawings, err := h.Drawings.List(c.Context(), user(c), key)
	if err != nil {
		return problem(c, err)
	}
	out := dto.SheetAnnotationsDto{Key: key.String(), Pages: make([]dto.SheetAnnotationPageDto, 0, len(drawings))}
	for _, drawing := range drawings {
		out.Pages = append(out.Pages, dto.SheetAnnotationPageDto{Page: drawing.Page, Data: drawing.Data, UpdatedAt: drawing.ChangedAt.Format(time.RFC3339)})
	}
	return c.JSON(out)
}

// PutSheetAnnotationPage godoc
// @Summary  Replace the caller's annotations on one page (empty document deletes them)
// @Tags     annotations
// @Accept   json
// @Param    body  body  dto.SheetAnnotationPutDto  true  "Page annotations"
// @Success  204
// @Router   /v1/annotations/page [put]
func (h Sheets) PutSheetAnnotationPage(c fiber.Ctx) error {
	var body dto.SheetAnnotationPutDto
	if err := c.Bind().Body(&body); err != nil {
		return badRequest(err)
	}
	key, err := domain.NewKey(body.Key)
	if err != nil {
		return problem(c, err)
	}
	drawing, err := domain.NewDrawing(body.Page, body.Data)
	if err != nil {
		return problem(c, err)
	}
	return noContent(c, h.Drawings.Save(c.Context(), user(c), key, drawing))
}

// GetNoteTempo godoc
// @Summary  Get the caller's metronome tempo for a PDF (tempo is missing when none is saved)
// @Tags     noteTempo
// @Produce  json
// @Param    key  query  string  true  "PDF key: note id or part:<club>:<score>:<part>"
// @Success  200  {object}  dto.NoteTempoDto
// @Router   /v1/note-tempo [get]
func (h Sheets) GetNoteTempo(c fiber.Ctx) error {
	key, err := domain.NewKey(c.Query("key"))
	if err != nil {
		return problem(c, err)
	}
	tempo, saved, err := h.Tempos.Get(c.Context(), user(c), key)
	if err != nil {
		return problem(c, err)
	}
	out := dto.NoteTempoDto{Key: key.String()}
	if saved {
		out.Tempo = &dto.TempoDto{Bpm: tempo.Bpm, BeatsPerBar: tempo.BeatsPerBar}
	}
	return c.JSON(out)
}

// PutNoteTempo godoc
// @Summary  Save the caller's metronome tempo for a PDF
// @Tags     noteTempo
// @Accept   json
// @Param    body  body  dto.NoteTempoPutDto  true  "Tempo"
// @Success  204
// @Router   /v1/note-tempo [put]
func (h Sheets) PutNoteTempo(c fiber.Ctx) error {
	var body dto.NoteTempoPutDto
	if err := c.Bind().Body(&body); err != nil {
		return badRequest(err)
	}
	key, err := domain.NewKey(body.Key)
	if err != nil {
		return problem(c, err)
	}
	tempo, err := domain.NewTempo(body.Bpm, body.BeatsPerBar)
	if err != nil {
		return problem(c, err)
	}
	return noContent(c, h.Tempos.Save(c.Context(), user(c), key, tempo))
}

// GetSheetView godoc
// @Summary  How the caller wants to see the read notes of a sheet (view is missing when nothing is saved)
// @Tags     sheetView
// @Produce  json
// @Param    key  query  string  true  "PDF key: note id or part:<club>:<score>:<part>"
// @Success  200  {object}  dto.SheetViewDto
// @Router   /v1/sheet-view [get]
func (h Sheets) GetSheetView(c fiber.Ctx) error {
	key, err := domain.NewKey(c.Query("key"))
	if err != nil {
		return problem(c, err)
	}
	view, saved, err := h.Views.Get(c.Context(), user(c), key)
	if err != nil {
		return problem(c, err)
	}
	out := dto.SheetViewDto{Key: key.String()}
	if saved {
		out.View = &dto.ViewDto{From: string(view.WrittenFor), To: string(view.PlayedOn), Octave: view.Octaves, ReadNotes: view.ReadNotes}
	}
	return c.JSON(out)
}

// PutSheetView godoc
// @Summary  Save how the caller wants to see the read notes of a sheet
// @Tags     sheetView
// @Accept   json
// @Param    body  body  dto.SheetViewPutDto  true  "View"
// @Success  204
// @Router   /v1/sheet-view [put]
func (h Sheets) PutSheetView(c fiber.Ctx) error {
	in, err := body[dto.SheetViewPutDto](c)
	if err != nil {
		return err
	}
	key, err := domain.NewKey(in.Key)
	if err != nil {
		return problem(c, err)
	}
	view, err := domain.NewView(domain.View{WrittenFor: domain.Instrument(in.From), PlayedOn: domain.Instrument(in.To), Octaves: in.Octave, ReadNotes: in.ReadNotes})
	if err != nil {
		return problem(c, err)
	}
	return noContent(c, h.Views.Save(c.Context(), user(c), key, view))
}

// PostText godoc
// @Summary  Read the printed text on a photo
// @Tags     text
// @Accept   mpfd
// @Produce  json
// @Param    file  formData  file  true  "Photo (JPEG or PNG)"
// @Success  200  {object}  dto.TextDto
// @Router   /v1/text [post]
func (h Sheets) PostText(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "no file provided")
	}
	photo, err := readUpload(header)
	if err != nil {
		return badRequest(err)
	}
	lines, err := h.Text.Read(c.Context(), photo)
	if err != nil {
		return problem(c, err)
	}
	out := dto.TextDto{Lines: make([]dto.TextLineDto, 0, len(lines))}
	for _, line := range lines {
		out.Lines = append(out.Lines, dto.TextLineDto(line))
	}
	return c.JSON(out)
}
