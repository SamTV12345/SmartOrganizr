package services

import (
	"context"

	"api_go/clubs/domain"
	"api_go/kernel"

	"github.com/google/uuid"
)

// Board is the pinboard.
type Board struct {
	posts     domain.Posts
	members   *Members
	people    People
	announcer Announcer
}

func NewBoard(posts domain.Posts, members *Members, people People, announcer Announcer) *Board {
	return &Board{posts, members, people, announcer}
}

func (s *Board) signed(ctx context.Context, posts []domain.Post, err error) ([]domain.Post, error) {
	if err != nil {
		return nil, err
	}
	authors := make([]kernel.UserID, len(posts))
	for i, post := range posts {
		authors[i] = post.Author
	}
	name, err := names(ctx, s.people, authors)
	for i := range posts {
		posts[i].AuthorName = name(posts[i].Author)
	}
	return posts, err
}

func (s *Board) one(ctx context.Context, club kernel.ClubID, id string) (domain.Post, error) {
	post, err := s.posts.Get(ctx, club, id)
	if err != nil {
		return post, err
	}
	posts, err := s.signed(ctx, []domain.Post{post}, nil)
	if err != nil {
		return post, err
	}
	return posts[0], nil
}

func (s *Board) List(ctx context.Context, club kernel.ClubID, user kernel.UserID, page domain.Page) ([]domain.Post, error) {
	if _, err := s.members.Membership(ctx, club, user); err != nil {
		return nil, err
	}
	posts, err := s.posts.List(ctx, club, page)
	return s.signed(ctx, posts, err)
}

func (s *Board) Recent(ctx context.Context, user kernel.UserID, limit int) ([]domain.Post, error) {
	posts, err := s.posts.Recent(ctx, user, domain.RecentPosts(limit))
	return s.signed(ctx, posts, err)
}

func (s *Board) mayWrite(ctx context.Context, club kernel.ClubID, user kernel.UserID) error {
	return s.members.mayWrite(ctx, club, user, domain.Board, domain.ErrBoardWrite)
}

func (s *Board) Publish(ctx context.Context, club kernel.ClubID, author kernel.UserID, title, body string, pinned bool) (domain.Post, error) {
	if err := s.mayWrite(ctx, club, author); err != nil {
		return domain.Post{}, err
	}
	post, err := domain.Post{ID: uuid.NewString(), Club: club, Author: author}.Write(title, body, pinned)
	if err != nil {
		return domain.Post{}, err
	}
	if err := s.posts.Create(ctx, post); err != nil {
		return domain.Post{}, err
	}
	if others, err := s.members.others(ctx, club, author); err == nil {
		s.announcer.PostPublished(ctx, others, post)
	}
	return s.one(ctx, club, post.ID)
}

func (s *Board) Change(ctx context.Context, club kernel.ClubID, user kernel.UserID, id, title, body string, pinned bool) (domain.Post, error) {
	if err := s.mayWrite(ctx, club, user); err != nil {
		return domain.Post{}, err
	}
	post, err := domain.Post{ID: id, Club: club}.Write(title, body, pinned)
	if err != nil {
		return domain.Post{}, err
	}
	if err := s.posts.Change(ctx, post); err != nil {
		return domain.Post{}, err
	}
	return s.one(ctx, club, id)
}

func (s *Board) Delete(ctx context.Context, club kernel.ClubID, user kernel.UserID, id string) error {
	if err := s.mayWrite(ctx, club, user); err != nil {
		return err
	}
	return s.posts.Delete(ctx, club, id)
}
