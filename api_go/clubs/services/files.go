package services

import (
	"context"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

type Files struct {
	files     domain.FileStore
	members   *Members
	people    People
	announcer Announcer
}

func NewFiles(files domain.FileStore, members *Members, people People, announcer Announcer) *Files {
	return &Files{files, members, people, announcer}
}

func (s *Files) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.File, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	files, err := s.files.List(ctx, club)
	if err != nil {
		return nil, err
	}
	uploaders := make([]kernel.UserID, len(files))
	for i, file := range files {
		uploaders[i] = file.Uploader
	}
	name, err := names(ctx, s.people, uploaders)
	for i := range files {
		files[i].UploaderName = name(files[i].Uploader)
	}
	return files, err
}

func (s *Files) MayWrite(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	return s.members.mayWrite(ctx, club, user, domain.Files, domain.ErrFilesWrite)
}

func (s *Files) Upload(ctx context.Context, club kernel.ClubID, user kernel.UserID, name, mimeType string, content []byte) (domain.File, error) {
	if err := s.MayWrite(ctx, club, user); err != nil {
		return domain.File{}, err
	}
	file, err := domain.NewFile(uuid.NewString(), club, user, name, mimeType, content)
	if err != nil {
		return domain.File{}, err
	}
	if err := s.files.Create(ctx, file); err != nil {
		return domain.File{}, err
	}
	if others, err := s.members.others(ctx, club, user); err == nil {
		s.announcer.FilePublished(ctx, others, file)
	}
	return s.one(ctx, file)
}

// one adds what only the database and the users know about a new file.
func (s *Files) one(ctx context.Context, file domain.File) (domain.File, error) {
	stored, err := s.files.Get(ctx, file.Club, file.ID)
	if err != nil {
		return file, err
	}
	name, err := names(ctx, s.people, []kernel.UserID{file.Uploader})
	stored.UploaderName = name(file.Uploader)
	return stored, err
}

func (s *Files) Get(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) (domain.File, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return domain.File{}, err
	}
	return s.files.Get(ctx, club, id)
}

func (s *Files) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if err := s.MayWrite(ctx, club, user); err != nil {
		return err
	}
	return s.files.Delete(ctx, club, id)
}
