package services

import (
	"context"
	"errors"

	"api_go/kernel"
	"api_go/library/domain"

	"github.com/google/uuid"
)

// Eyes reads what is on a photo when the text on it was not enough.
type Eyes interface {
	// Title returns "" on servers that cannot do this.
	Title(ctx context.Context, imageBase64, mimeType string) (string, error)
}

// Inventory finds out which paper is in which folder.
type Inventory struct {
	inventory domain.Inventory
	elements  domain.Elements
	eyes      Eyes
}

func NewInventory(inventory domain.Inventory, elements domain.Elements, eyes Eyes) *Inventory {
	return &Inventory{inventory, elements, eyes}
}

// Identify looks for the piece on a photo.
func (s *Inventory) Identify(ctx context.Context, owner kernel.UserID, text, imageBase64, mimeType string) ([]domain.Candidate, error) {
	notes, _, err := s.elements.Notes(ctx, owner, "", nil)
	if err != nil {
		return nil, err
	}
	candidates := domain.Rank(notes, text, domain.ViaText)
	if !domain.Convincing(candidates) && imageBase64 != "" {
		if title, err := s.eyes.Title(ctx, imageBase64, mimeType); err == nil && title != "" {
			candidates = append(candidates, domain.Rank(notes, title, domain.ViaAI)...)
		}
	}
	return domain.Best(candidates...), nil
}

// missing says the same about everything that is not there or not the user's.
func missing(err error) error {
	if errors.Is(err, domain.ErrNoteNotFound) || errors.Is(err, domain.ErrFolderNotFound) {
		return domain.ErrNotFound
	}
	return err
}

func (s *Inventory) Number(ctx context.Context, owner kernel.UserID, note kernel.NoteID) (int, error) {
	if _, err := s.elements.Note(ctx, owner, note); err != nil {
		return 0, missing(err)
	}
	return s.inventory.Number(ctx, owner, note)
}

// Found is a piece with the places where it should be and where it was.
type Found struct {
	Note domain.Note
	Home *domain.Folder
	Seen *domain.LastSeen
}

func (s *Inventory) ByNumber(ctx context.Context, owner kernel.UserID, number int) (Found, error) {
	id, err := s.inventory.ByNumber(ctx, owner, number)
	if err != nil {
		return Found{}, err
	}
	return s.Trace(ctx, owner, id)
}

// Trace says where a piece belongs and where it was seen last.
func (s *Inventory) Trace(ctx context.Context, owner kernel.UserID, id kernel.NoteID) (Found, error) {
	note, err := s.elements.Note(ctx, owner, id)
	if err != nil {
		return Found{}, missing(err)
	}
	found := Found{Note: note}
	if folder, err := s.elements.Folder(ctx, owner, note.Folder); err == nil {
		found.Home = &folder
	}
	seen, err := s.inventory.LastSeen(ctx, []kernel.NoteID{id})
	if last, ok := seen[id]; ok {
		found.Seen = &last
	}
	return found, err
}

// Tag makes a new tag for a folder; the old one stops working.
func (s *Inventory) Tag(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) (string, error) {
	if _, err := s.elements.Folder(ctx, owner, folder); err != nil {
		return "", missing(err)
	}
	tag := uuid.NewString()
	return tag, s.inventory.Tag(ctx, owner, folder, tag)
}

func (s *Inventory) ByTag(ctx context.Context, owner kernel.UserID, tag string) (domain.Folder, error) {
	id, err := s.inventory.ByTag(ctx, owner, tag)
	if err != nil {
		return domain.Folder{}, err
	}
	folder, err := s.elements.Folder(ctx, owner, id)
	return folder, missing(err)
}

func (s *Inventory) Start(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) (string, error) {
	if _, err := s.elements.Folder(ctx, owner, folder); err != nil {
		return "", missing(err)
	}
	sweep := domain.Sweep{ID: uuid.NewString(), Owner: owner, Folder: folder}
	return sweep.ID, s.inventory.Start(ctx, sweep)
}

func (s *Inventory) open(ctx context.Context, owner kernel.UserID, id string) (domain.Sweep, error) {
	sweep, err := s.inventory.Sweep(ctx, owner, id)
	if err != nil {
		return sweep, err
	}
	return sweep, sweep.Open()
}

type Sighted struct {
	Note   domain.Note
	Number int
	Before bool // it had been sighted already
}

// Sight notes that a piece is in the folder. This is also when it gets its number, since
// somebody has the paper in hand.
func (s *Inventory) Sight(ctx context.Context, owner kernel.UserID, sweepID string, sighting domain.Sighting) (Sighted, error) {
	sweep, err := s.open(ctx, owner, sweepID)
	if err != nil {
		return Sighted{}, err
	}
	note, err := s.elements.Note(ctx, owner, sighting.Note)
	if err != nil {
		return Sighted{}, missing(err)
	}
	isNew, number, err := s.inventory.Sight(ctx, sweep, sighting)
	return Sighted{note, number, !isNew}, err
}

// SweepReport also knows where things came from and where the missing ones were seen.
type SweepReport struct {
	domain.Report
	Folders map[kernel.FolderID]string
	Seen    map[kernel.NoteID]domain.LastSeen
}

func (s *Inventory) Complete(ctx context.Context, owner kernel.UserID, id string) (SweepReport, error) {
	sweep, err := s.open(ctx, owner, id)
	if err != nil {
		return SweepReport{}, err
	}
	if err := s.inventory.Complete(ctx, sweep); err != nil {
		return SweepReport{}, err
	}
	sighted, err := s.sighted(ctx, sweep)
	if err != nil {
		return SweepReport{}, err
	}
	expected, err := s.in(ctx, owner, sweep.Folder)
	if err != nil {
		return SweepReport{}, err
	}
	report := SweepReport{Report: sweep.Report(sighted, expected)}
	if report.Folders, err = s.folderNames(ctx, owner); err != nil {
		return SweepReport{}, err
	}
	report.Seen, err = s.inventory.LastSeen(ctx, idsOf(report.Missing))
	return report, err
}

func idsOf(notes []domain.Note) []kernel.NoteID {
	ids := make([]kernel.NoteID, len(notes))
	for i, note := range notes {
		ids[i] = note.ID
	}
	return ids
}

func (s *Inventory) sighted(ctx context.Context, sweeps ...domain.Sweep) (map[kernel.NoteID]domain.Note, error) {
	var ids []kernel.NoteID
	for _, sweep := range sweeps {
		for _, sighting := range sweep.Sightings {
			ids = append(ids, sighting.Note)
		}
	}
	notes := map[kernel.NoteID]domain.Note{}
	if len(ids) == 0 {
		return notes, nil
	}
	found, err := s.elements.FindNotes(ctx, ids)
	for _, note := range found {
		notes[note.ID] = note
	}
	return notes, err
}

func (s *Inventory) in(ctx context.Context, owner kernel.UserID, folder kernel.FolderID) ([]domain.Note, error) {
	elements, err := s.elements.Children(ctx, owner, folder)
	var notes []domain.Note
	for _, element := range elements {
		if element.Note != nil {
			notes = append(notes, *element.Note)
		}
	}
	return notes, err
}

func (s *Inventory) folderNames(ctx context.Context, owner kernel.UserID) (map[kernel.FolderID]string, error) {
	folders, err := s.elements.Folders(ctx, owner)
	names := make(map[kernel.FolderID]string, len(folders))
	for _, folder := range folders {
		names[folder.ID] = folder.Name
	}
	return names, err
}

func (s *Inventory) Cancel(ctx context.Context, owner kernel.UserID, id string) error {
	sweep, err := s.open(ctx, owner, id)
	if err != nil {
		return err
	}
	return s.inventory.Cancel(ctx, sweep)
}

// History returns the sweeps of the past, newest first.
func (s *Inventory) History(ctx context.Context, owner kernel.UserID, limit int) ([]domain.Sweep, error) {
	sweeps, err := s.inventory.Completed(ctx, owner)
	return sweeps[:min(len(sweeps), domain.HistoryLimit(limit))], err
}

// PastSweep is what a sweep found at its time. It does not say again what is missing,
// since that depends on where things belong now.
type PastSweep struct {
	domain.Sweep
	Notes map[kernel.NoteID]domain.Note
}

func (s *Inventory) Past(ctx context.Context, owner kernel.UserID, id string) (PastSweep, error) {
	sweep, err := s.inventory.Sweep(ctx, owner, id)
	if err != nil {
		return PastSweep{}, err
	}
	notes, err := s.sighted(ctx, sweep)
	return PastSweep{sweep, notes}, err
}

// Move makes the swept folder the home of pieces that were found in it.
func (s *Inventory) Move(ctx context.Context, owner kernel.UserID, id string, notes []kernel.NoteID) error {
	sweep, err := s.inventory.Sweep(ctx, owner, id)
	if err != nil {
		return err
	}
	if err := sweep.CheckMoves(notes); err != nil {
		return err
	}
	return s.elements.MoveNotes(ctx, owner, notes, sweep.Folder)
}

// Attention is what somebody should look after, as the latest sweep of each folder shows.
type Attention struct {
	Missing, Incomplete []Lost
}

type Lost struct {
	Note   domain.Note
	Folder domain.Sweep
	Seen   *domain.LastSeen
}

// Attention says nothing about folders whose inventory nobody has taken.
func (s *Inventory) Attention(ctx context.Context, owner kernel.UserID) (Attention, error) {
	sweeps, err := s.inventory.Completed(ctx, owner)
	if err != nil {
		return Attention{}, err
	}
	latest := domain.LatestByFolder(sweeps)
	sighted, err := s.sighted(ctx, latest...)
	if err != nil {
		return Attention{}, err
	}
	var attention Attention
	var ids []kernel.NoteID
	for _, sweep := range latest {
		expected, err := s.in(ctx, owner, sweep.Folder)
		if err != nil {
			return Attention{}, err
		}
		report := sweep.Report(sighted, expected)
		for _, note := range report.Missing {
			attention.Missing = append(attention.Missing, Lost{Note: note, Folder: sweep})
			ids = append(ids, note.ID)
		}
		for _, sighting := range sweep.Sightings {
			if sighting.Incomplete {
				attention.Incomplete = append(attention.Incomplete, Lost{Note: sighted[sighting.Note], Folder: sweep})
			}
		}
	}
	seen, err := s.inventory.LastSeen(ctx, ids)
	for i, lost := range attention.Missing {
		if last, ok := seen[lost.Note.ID]; ok {
			attention.Missing[i].Seen = &last
		}
	}
	return attention, err
}
