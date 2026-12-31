package persistence

import (
	"context"
	"database/sql"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
)

type Posts struct{ queries *sqlc.Queries }

var _ domain.Posts = Posts{}

func NewPosts(db *sql.DB) Posts { return Posts{sqlc.New(db)} }

func toPost(row sqlc.ClubPinboardPost) domain.Post {
	return domain.Post{
		ID: row.ID, Club: kernel.ClubID(row.ClubID), Author: kernel.UserID(row.AuthorUserID),
		Title: row.Title, Body: row.Body, Pinned: row.Pinned, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (r Posts) Get(ctx context.Context, club kernel.ClubID, id string) (domain.Post, error) {
	row, err := r.queries.GetPost(ctx, sqlc.GetPostParams{ID: id, ClubID: string(club)})
	return toPost(row), or(err, domain.ErrPostNotFound)
}

func (r Posts) List(ctx context.Context, club kernel.ClubID, page domain.Page) ([]domain.Post, error) {
	rows, err := r.queries.ListPosts(ctx, sqlc.ListPostsParams{ClubID: string(club), Limit: int32(page.Limit), Offset: int32(page.Offset)})
	posts := make([]domain.Post, 0, len(rows))
	for _, row := range rows {
		posts = append(posts, toPost(row))
	}
	return posts, err
}

func (r Posts) Recent(ctx context.Context, user kernel.UserID, limit int) ([]domain.Post, error) {
	rows, err := r.queries.ListRecentPosts(ctx, sqlc.ListRecentPostsParams{UserID: string(user), Limit: int32(limit)})
	posts := make([]domain.Post, 0, len(rows))
	for _, row := range rows {
		post := toPost(row.ClubPinboardPost)
		post.ClubName = row.ClubName
		posts = append(posts, post)
	}
	return posts, err
}

func (r Posts) Create(ctx context.Context, post domain.Post) error {
	return r.queries.CreatePost(ctx, sqlc.CreatePostParams{
		ID: post.ID, ClubID: string(post.Club), AuthorUserID: string(post.Author), Title: post.Title, Body: post.Body, Pinned: post.Pinned,
	})
}

func (r Posts) Change(ctx context.Context, post domain.Post) error {
	return r.queries.UpdatePost(ctx, sqlc.UpdatePostParams{ID: post.ID, ClubID: string(post.Club), Title: post.Title, Body: post.Body, Pinned: post.Pinned})
}

func (r Posts) Delete(ctx context.Context, club kernel.ClubID, id string) error {
	return r.queries.DeletePost(ctx, sqlc.DeletePostParams{ID: id, ClubID: string(club)})
}

type Files struct{ queries *sqlc.Queries }

var _ domain.FileStore = Files{}

func NewFiles(db *sql.DB) Files { return Files{sqlc.New(db)} }

func (r Files) Get(ctx context.Context, club kernel.ClubID, id string) (domain.File, error) {
	row, err := r.queries.GetFile(ctx, sqlc.GetFileParams{ID: id, ClubID: string(club)})
	return domain.File{
		ID: row.ID, Club: club, Name: row.Name, MimeType: row.MimeType, Size: row.SizeBytes,
		Uploader: kernel.UserID(row.UploadedByUserID), CreatedAt: row.CreatedAt, Content: row.Content,
	}, or(err, domain.ErrFileNotFound)
}

func (r Files) List(ctx context.Context, club kernel.ClubID) ([]domain.File, error) {
	rows, err := r.queries.ListFiles(ctx, string(club))
	files := make([]domain.File, 0, len(rows))
	for _, row := range rows {
		files = append(files, domain.File{
			ID: row.ID, Club: club, Name: row.Name, MimeType: row.MimeType, Size: row.SizeBytes,
			Uploader: kernel.UserID(row.UploadedByUserID), CreatedAt: row.CreatedAt,
		})
	}
	return files, err
}

func (r Files) Create(ctx context.Context, file domain.File) error {
	return r.queries.CreateFile(ctx, sqlc.CreateFileParams{
		ID: file.ID, ClubID: string(file.Club), Name: file.Name, MimeType: file.MimeType, SizeBytes: file.Size,
		Content: file.Content, UploadedByUserID: string(file.Uploader),
	})
}

func (r Files) Delete(ctx context.Context, club kernel.ClubID, id string) error {
	return r.queries.DeleteFile(ctx, sqlc.DeleteFileParams{ID: id, ClubID: string(club)})
}
