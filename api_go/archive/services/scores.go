// Package services holds the use cases of a club's archive.
package services

import (
	"context"

	"api_go/archive/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

// Clubs is what the archive needs from the clubs. The wiring fulfils it.
type Clubs interface {
	// Section fails for strangers and returns the section of a member, "" without one.
	Section(ctx context.Context, club kernel.ClubID, user kernel.UserID) (kernel.SectionID, error)
	// Manager fails for everybody who may not change the archive.
	Manager(ctx context.Context, club kernel.ClubID, user kernel.UserID) error
	Sections(ctx context.Context, club kernel.ClubID) (names map[kernel.SectionID]string, err error)
}

type Scores struct {
	scores domain.Scores
	clubs  Clubs
}

func NewScores(scores domain.Scores, clubs Clubs) *Scores { return &Scores{scores, clubs} }

func (s *Scores) member(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	_, err := s.clubs.Section(ctx, club, user)
	return err
}

func (s *Scores) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Score, error) {
	if err := s.member(ctx, club, user); err != nil {
		return nil, err
	}
	return s.scores.List(ctx, club)
}

// Detail is a score with everything there is to know about its parts.
type Detail struct {
	domain.Score
	Parts    []domain.Part
	Sections map[kernel.SectionID]string // names
}

func (s *Scores) Get(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.ScoreID) (Detail, error) {
	if err := s.member(ctx, club, user); err != nil {
		return Detail{}, err
	}
	return s.detail(ctx, club, id)
}

func (s *Scores) detail(ctx context.Context, club kernel.ClubID, id kernel.ScoreID) (Detail, error) {
	score, err := s.scores.Get(ctx, club, id)
	if err != nil {
		return Detail{}, err
	}
	parts, err := s.scores.Parts(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	sections, err := s.clubs.Sections(ctx, club)
	score.PartCount = len(parts)
	return Detail{score, parts, sections}, err
}

// All is for other parts of the server and does not ask who wants to know.
func (s *Scores) All(ctx context.Context, club kernel.ClubID) ([]domain.Score, error) {
	return s.scores.List(ctx, club)
}

func (s *Scores) Create(ctx context.Context, user kernel.UserID, score domain.Score) (Detail, error) {
	if err := s.clubs.Manager(ctx, score.Club, user); err != nil {
		return Detail{}, err
	}
	score, err := domain.NewScore(score)
	if err != nil {
		return Detail{}, err
	}
	score.ID = kernel.ScoreID(uuid.NewString())
	if err := s.scores.Create(ctx, score); err != nil {
		return Detail{}, err
	}
	return s.detail(ctx, score.Club, score.ID)
}

func (s *Scores) Change(ctx context.Context, user kernel.UserID, score domain.Score) (Detail, error) {
	if err := s.clubs.Manager(ctx, score.Club, user); err != nil {
		return Detail{}, err
	}
	score, err := domain.NewScore(score)
	if err != nil {
		return Detail{}, err
	}
	if err := s.scores.Change(ctx, score); err != nil {
		return Detail{}, err
	}
	return s.detail(ctx, score.Club, score.ID)
}

func (s *Scores) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id kernel.ScoreID) error {
	if err := s.clubs.Manager(ctx, club, user); err != nil {
		return err
	}
	return s.scores.Delete(ctx, club, id)
}

// toChange makes sure that a manager is at work on a score of the club, with a section of it.
func (s *Scores) toChange(ctx context.Context, club kernel.ClubID, user kernel.UserID, part domain.Part) (domain.Part, error) {
	if err := s.clubs.Manager(ctx, club, user); err != nil {
		return part, err
	}
	if _, err := s.scores.Get(ctx, club, part.Score); err != nil {
		return part, err
	}
	part, err := domain.NewPart(part)
	if err != nil || part.Section == "" {
		return part, err
	}
	sections, err := s.clubs.Sections(ctx, club)
	if _, known := sections[part.Section]; err == nil && !known {
		err = domain.ErrSection
	}
	return part, err
}

func (s *Scores) AddPart(ctx context.Context, club kernel.ClubID, user kernel.UserID, part domain.Part, content []byte) (Detail, error) {
	part, err := s.toChange(ctx, club, user, part)
	if err != nil {
		return Detail{}, err
	}
	if err := domain.CheckPDF(content); err != nil {
		return Detail{}, err
	}
	part.ID, part.Size = kernel.PartID(uuid.NewString()), int64(len(content))
	if err := s.scores.AddPart(ctx, part, content); err != nil {
		return Detail{}, err
	}
	return s.detail(ctx, club, part.Score)
}

func (s *Scores) ChangePart(ctx context.Context, club kernel.ClubID, user kernel.UserID, part domain.Part) (Detail, error) {
	part, err := s.toChange(ctx, club, user, part)
	if err != nil {
		return Detail{}, err
	}
	if err := s.scores.ChangePart(ctx, part); err != nil {
		return Detail{}, err
	}
	return s.detail(ctx, club, part.Score)
}

func (s *Scores) DeletePart(ctx context.Context, club kernel.ClubID, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error {
	if err := s.clubs.Manager(ctx, club, user); err != nil {
		return err
	}
	if _, err := s.scores.Get(ctx, club, score); err != nil {
		return err
	}
	return s.scores.DeletePart(ctx, score, part)
}

func (s *Scores) exists(ctx context.Context, club kernel.ClubID, score kernel.ScoreID, part kernel.PartID) error {
	exists, err := s.scores.HasPart(ctx, club, score, part)
	if err == nil && !exists {
		err = domain.ErrPartNotFound
	}
	return err
}

// MayRead and MayChange check a part for others who keep something about it.
func (s *Scores) MayRead(ctx context.Context, club kernel.ClubID, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error {
	if err := s.member(ctx, club, user); err != nil {
		return err
	}
	return s.exists(ctx, club, score, part)
}

func (s *Scores) MayChange(ctx context.Context, club kernel.ClubID, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error {
	if err := s.clubs.Manager(ctx, club, user); err != nil {
		return err
	}
	return s.exists(ctx, club, score, part)
}

func (s *Scores) PDF(ctx context.Context, club kernel.ClubID, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) ([]byte, error) {
	if err := s.MayRead(ctx, club, user, score, part); err != nil {
		return nil, err
	}
	return s.scores.Content(ctx, club, part)
}

// Content is for other parts of the server and does not ask who wants to know.
func (s *Scores) Content(ctx context.Context, club kernel.ClubID, part kernel.PartID) ([]byte, error) {
	return s.scores.Content(ctx, club, part)
}

// Choose remembers what the member plays.
func (s *Scores) Choose(ctx context.Context, club kernel.ClubID, user kernel.UserID, score kernel.ScoreID, part kernel.PartID) error {
	if err := s.MayRead(ctx, club, user, score, part); err != nil {
		return err
	}
	return s.scores.Choose(ctx, user, score, part)
}

// AllParts returns the parts of every score of the club.
func (s *Scores) AllParts(ctx context.Context, club kernel.ClubID) ([]domain.Part, error) {
	return s.scores.PartsOf(ctx, club)
}

// Selections says for every score with parts what the member plays.
func (s *Scores) Selections(ctx context.Context, club kernel.ClubID, user kernel.UserID) (map[kernel.ScoreID]domain.Selection, error) {
	section, err := s.clubs.Section(ctx, club, user)
	if err != nil {
		return nil, err
	}
	parts, err := s.scores.PartsOf(ctx, club)
	if err != nil {
		return nil, err
	}
	chosen, err := s.scores.Choices(ctx, club, user)
	if err != nil {
		return nil, err
	}
	byScore := map[kernel.ScoreID][]domain.Part{}
	for _, part := range parts {
		byScore[part.Score] = append(byScore[part.Score], part)
	}
	selections := make(map[kernel.ScoreID]domain.Selection, len(byScore))
	for score, parts := range byScore {
		selections[score] = domain.Select(parts, section, chosen[score])
	}
	return selections, nil
}
