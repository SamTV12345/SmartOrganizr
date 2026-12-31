// Package persistence keeps chats and devices in MySQL.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"api_go/kernel"
	"api_go/messaging/domain"
	"api_go/messaging/persistence/sqlc"
	"api_go/messaging/webpush"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Chats struct{ queries *sqlc.Queries }

var _ domain.Chats = Chats{}

func NewChats(db *sql.DB) Chats { return Chats{sqlc.New(db)} }

func toChat(row sqlc.ClubChat) domain.Chat {
	return domain.Chat{ID: row.ID, Club: kernel.ClubID(row.ClubID), Members: [2]kernel.UserID{kernel.UserID(row.UserAID), kernel.UserID(row.UserBID)}}
}

func (r Chats) Get(ctx context.Context, id string) (domain.Chat, error) {
	row, err := r.queries.GetChat(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Chat{}, domain.ErrChatNotFound
	}
	return toChat(row), err
}

func (r Chats) Open(ctx context.Context, chat domain.Chat) (domain.Chat, error) {
	known := sqlc.FindChatParams{ClubID: string(chat.Club), UserAID: string(chat.Members[0]), UserBID: string(chat.Members[1])}
	row, err := r.queries.FindChat(ctx, known)
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return toChat(row), err
	}
	err = r.queries.CreateChat(ctx, sqlc.CreateChatParams{ID: chat.ID, ClubID: known.ClubID, UserAID: known.UserAID, UserBID: known.UserBID})
	if mysqltx.IsDuplicate(err) { // the other one was faster
		row, err = r.queries.FindChat(ctx, known)
		return toChat(row), err
	}
	return chat, err
}

func (r Chats) List(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Overview, error) {
	rows, err := r.queries.ListChats(ctx, sqlc.ListChatsParams{ClubID: string(club), UserID: string(user)})
	chats := make([]domain.Overview, 0, len(rows))
	for _, row := range rows {
		overview := domain.Overview{Chat: toChat(row.ClubChat), Unread: int(row.Unread)}
		if row.LastID.Valid {
			overview.Last = &domain.ChatMessage{
				ID: row.LastID.String, Chat: row.ClubChat.ID, Sender: kernel.UserID(row.SenderUserID.String),
				Content: row.Content.String, CreatedAt: row.LastAt.Time,
			}
		}
		chats = append(chats, overview)
	}
	return chats, err
}

func (r Chats) Unread(ctx context.Context, user kernel.UserID) (map[kernel.ClubID]int, error) {
	rows, err := r.queries.CountUnread(ctx, sqlc.CountUnreadParams{UserID: string(user)})
	unread := make(map[kernel.ClubID]int, len(rows))
	for _, row := range rows {
		unread[kernel.ClubID(row.ClubID)] = int(row.Unread)
	}
	return unread, err
}

func (r Chats) MarkRead(ctx context.Context, chat string, user kernel.UserID) error {
	return r.queries.MarkRead(ctx, sqlc.MarkReadParams{ChatID: chat, UserID: string(user)})
}

func (r Chats) Write(ctx context.Context, message domain.ChatMessage) error {
	return r.queries.CreateMessage(ctx, sqlc.CreateMessageParams{
		ID: message.ID, ChatID: message.Chat, SenderUserID: string(message.Sender), Content: message.Content,
	})
}

func (r Chats) Messages(ctx context.Context, chat string, before *time.Time, limit int) ([]domain.ChatMessage, error) {
	rows, err := r.queries.ListMessages(ctx, sqlc.ListMessagesParams{ChatID: chat, Before: sqlnull.Time(before), Limit: int32(limit)})
	messages := make([]domain.ChatMessage, 0, len(rows))
	for _, row := range slices.Backward(rows) {
		messages = append(messages, domain.ChatMessage{
			ID: row.ID, Chat: row.ChatID, Sender: kernel.UserID(row.SenderUserID), Content: row.Content, CreatedAt: row.CreatedAt,
		})
	}
	return messages, err
}

type Devices struct{ queries *sqlc.Queries }

var (
	_ domain.Devices   = Devices{}
	_ webpush.KeyStore = Devices{}
)

func NewDevices(db *sql.DB) Devices { return Devices{sqlc.New(db)} }

func (r Devices) Save(ctx context.Context, device domain.Device) (bool, error) {
	rows, err := r.queries.SaveDevice(ctx, sqlc.SaveDeviceParams{
		ID: device.ID, UserID: string(device.User), Endpoint: device.Endpoint, P256dh: device.P256dh, Auth: device.Auth,
		Language: device.Language, Events: device.Events, Messages: device.Messages,
	})
	return rows == 1, err // MySQL counts 2 for an update
}

func (r Devices) Of(ctx context.Context, user kernel.UserID) ([]domain.Device, error) {
	rows, err := r.queries.ListDevices(ctx, string(user))
	devices := make([]domain.Device, 0, len(rows))
	for _, row := range rows {
		devices = append(devices, domain.Device{
			ID: row.ID, User: user, Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth,
			Language: row.Language, Events: row.Events, Messages: row.Messages,
		})
	}
	return devices, err
}

func (r Devices) Remove(ctx context.Context, user kernel.UserID, id string) error {
	return r.queries.DeleteDevice(ctx, sqlc.DeleteDeviceParams{ID: id, UserID: string(user)})
}

func (r Devices) Keys(ctx context.Context, create func() (webpush.Keys, error)) (webpush.Keys, error) {
	row, err := r.queries.GetPushKey(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		keys, err := create()
		if err != nil {
			return keys, err
		}
		// Another instance may have been faster; then its keys count.
		if err := r.queries.InsertPushKey(ctx, sqlc.InsertPushKeyParams{PublicKey: keys.Public, PrivateKey: keys.Private}); err != nil {
			return keys, err
		}
		row, err = r.queries.GetPushKey(ctx)
		return webpush.Keys{Public: row.PublicKey, Private: row.PrivateKey}, err
	}
	return webpush.Keys{Public: row.PublicKey, Private: row.PrivateKey}, err
}
