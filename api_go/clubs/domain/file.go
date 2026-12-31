package domain

import (
	"context"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

type File struct {
	ID           string
	Club         kernel.ClubID
	Name         string
	MimeType     string
	Size         int64
	Uploader     kernel.UserID
	UploaderName string
	CreatedAt    time.Time
	Content      []byte // only set where the file itself is needed
}

const MaxFileSize = 25 << 20

var (
	ErrFileTooLarge = fault.New(fault.TooLarge, "file exceeds the 25 MB limit")
	ErrFileNotFound = fault.New(fault.NotFound, "file not found")
	ErrFilesWrite   = fault.New(fault.Forbidden, "no write access to files")
)

func NewFile(id string, club kernel.ClubID, uploader kernel.UserID, name, mimeType string, content []byte) (File, error) {
	if len(content) > MaxFileSize {
		return File{}, ErrFileTooLarge
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	return File{ID: id, Club: club, Name: name, MimeType: mimeType, Size: int64(len(content)), Uploader: uploader, Content: content}, nil
}

type FileStore interface {
	Get(ctx context.Context, club kernel.ClubID, id string) (File, error)
	// List leaves out the content.
	List(ctx context.Context, club kernel.ClubID) ([]File, error)
	Create(ctx context.Context, file File) error
	Delete(ctx context.Context, club kernel.ClubID, id string) error
}
