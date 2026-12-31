package domain

import (
	"context"
	"strings"
	"time"

	"api_go/kernel"
	"api_go/platform/fault"
)

// Post is a note on the pinboard.
type Post struct {
	ID        string
	Club      kernel.ClubID
	Author    kernel.UserID
	Title     string
	Body      string
	Pinned    bool
	CreatedAt time.Time
	UpdatedAt time.Time

	AuthorName string
	ClubName   string // only for posts of several clubs
}

var (
	ErrPostTitle    = fault.New(fault.Invalid, "title is required")
	ErrPostNotFound = fault.New(fault.NotFound, "not found")
	ErrBoardWrite   = fault.New(fault.Forbidden, "no write access to pinboard")
)

// Write replaces what the post says.
func (p Post) Write(title, body string, pinned bool) (Post, error) {
	p.Title, p.Body, p.Pinned = strings.TrimSpace(title), strings.TrimSpace(body), pinned
	if p.Title == "" {
		return p, ErrPostTitle
	}
	return p, nil
}

const (
	defaultPosts = 20
	recentPosts  = 10
	maxRecent    = 50
)

// Page is a part of a long list.
type Page struct{ Limit, Offset int }

func PageOfPosts(limit, offset int) Page {
	if limit <= 0 {
		limit = defaultPosts
	}
	return Page{limit, max(offset, 0)}
}

func RecentPosts(limit int) int {
	if limit <= 0 {
		limit = recentPosts
	}
	return min(limit, maxRecent)
}

type Posts interface {
	Get(ctx context.Context, club kernel.ClubID, id string) (Post, error)
	// List has pinned posts first.
	List(ctx context.Context, club kernel.ClubID, page Page) ([]Post, error)
	// Recent returns the newest posts of all clubs the user is in.
	Recent(ctx context.Context, user kernel.UserID, limit int) ([]Post, error)
	Create(ctx context.Context, post Post) error
	Change(ctx context.Context, post Post) error
	Delete(ctx context.Context, club kernel.ClubID, id string) error
}
