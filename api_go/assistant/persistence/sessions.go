// Package persistence keeps the chats with the assistant in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/assistant/domain"
	"api_go/assistant/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
)

type Sessions struct{ db *sql.DB }

var _ domain.Sessions = Sessions{}

func NewSessions(db *sql.DB) Sessions { return Sessions{db} }

func toSession(row sqlc.AiChatSession) domain.Session {
	return domain.Session{ID: row.ID, User: kernel.UserID(row.UserFk), Title: row.Title, UpdatedAt: row.UpdatedAt}
}

func (r Sessions) Get(ctx context.Context, user kernel.UserID, id string) (domain.Session, error) {
	row, err := sqlc.New(r.db).GetSession(ctx, sqlc.GetSessionParams{ID: id, UserFk: string(user)})
	if errors.Is(err, sql.ErrNoRows) {
		err = domain.ErrSessionNotFound
	}
	return toSession(row), err
}

func (r Sessions) List(ctx context.Context, user kernel.UserID) ([]domain.Session, error) {
	rows, err := sqlc.New(r.db).ListSessions(ctx, string(user))
	sessions := make([]domain.Session, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, toSession(row))
	}
	return sessions, err
}

func (r Sessions) Create(ctx context.Context, session domain.Session) error {
	return sqlc.New(r.db).CreateSession(ctx, sqlc.CreateSessionParams{ID: session.ID, UserFk: string(session.User)})
}

func (r Sessions) Delete(ctx context.Context, id string) error {
	return sqlc.New(r.db).DeleteSession(ctx, id)
}

func (r Sessions) Messages(ctx context.Context, session string) ([]domain.Message, error) {
	rows, err := sqlc.New(r.db).ListMessages(ctx, session)
	messages := make([]domain.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, domain.Message{ID: row.ID, Role: domain.Role(row.Role), Content: row.Content, CreatedAt: row.CreatedAt})
	}
	return messages, err
}

func (r Sessions) Add(ctx context.Context, session string, message domain.Message, title string) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.CreateMessage(ctx, sqlc.CreateMessageParams{SessionFk: session, Role: string(message.Role), Content: message.Content}); err != nil {
			return err
		}
		if title != "" {
			if err := queries.SetTitle(ctx, sqlc.SetTitleParams{ID: session, Title: title}); err != nil {
				return err
			}
		}
		return queries.Touch(ctx, session)
	})
}
