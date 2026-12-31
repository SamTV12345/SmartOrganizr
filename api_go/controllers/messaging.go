package controllers

import (
	"api_go/controllers/dto"
	"api_go/kernel"
	"api_go/messaging/domain"
	"api_go/messaging/live"
	"api_go/messaging/services"
	"bufio"
	"encoding/json"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Messaging is the HTTP side of chats and news.
type Messaging struct {
	Chats *services.Chats
	Push  *services.Push
	Live  *live.Hub
}

// GetClubMessageCandidates godoc
// @Summary  List members who can be chatted with
// @Tags     messages
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubMessageCandidateDto
// @Router   /v1/clubs/{clubId}/messages/candidates [get]
func (h Messaging) GetClubMessageCandidates(c fiber.Ctx) error {
	candidates, err := h.Chats.Candidates(c.Context(), club(c), user(c))
	return answer(c, each(candidates, func(p services.Candidate) dto.ClubMessageCandidateDto {
		return dto.ClubMessageCandidateDto{UserID: string(p.ID), DisplayName: p.Name, Email: p.Email}
	}), err)
}

// GetClubChats godoc
// @Summary  List the user's chats in a club
// @Tags     messages
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubChatSummaryDto
// @Router   /v1/clubs/{clubId}/messages/chats [get]
func (h Messaging) GetClubChats(c fiber.Ctx) error {
	chats, err := h.Chats.List(c.Context(), club(c), user(c))
	return answer(c, each(chats, chatDto), err)
}

func chatDto(chat services.Conversation) dto.ClubChatSummaryDto {
	out := dto.ClubChatSummaryDto{
		ChatID: chat.Chat.ID, ClubID: string(chat.Chat.Club), OtherUserID: string(chat.Other.ID),
		OtherDisplayName: chat.Other.Name, OtherEmail: chat.Other.Email, UnreadCount: chat.Unread,
	}
	if chat.Last != nil {
		out.LastMessage, out.LastSenderUserID, out.LastMessageAt = chat.Last.Content, string(chat.Last.Sender), optionalTime(&chat.Last.CreatedAt)
	}
	return out
}

// CreateClubChat godoc
// @Summary  Start a new chat with a recipient
// @Tags     messages
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                   true  "Club ID"
// @Param    body    body  dto.ClubChatCreateDto    true  "New chat payload"
// @Success  200     {object} dto.ClubChatCreatedDto
// @Router   /v1/clubs/{clubId}/messages/chats [post]
func (h Messaging) CreateClubChat(c fiber.Ctx) error {
	in, err := body[dto.ClubChatCreateDto](c)
	if err != nil {
		return err
	}
	id, err := h.Chats.Start(c.Context(), club(c), user(c), kernel.UserID(in.RecipientUserID), in.Content)
	return answer(c, dto.ClubChatCreatedDto{ChatID: id}, err)
}

// GetClubChatMessages godoc
// @Summary  List messages in a chat
// @Tags     messages
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Param    chatId  path   string  true   "Chat ID"
// @Param    limit   query  int     false  "Page size (default 50)"
// @Param    before  query  string  false  "RFC3339 timestamp; returns the page strictly older than this"
// @Success  200     {array}  dto.ClubChatMessageDto
// @Router   /v1/clubs/{clubId}/messages/chats/{chatId} [get]
func (h Messaging) GetClubChatMessages(c fiber.Ctx) error {
	// Wrong hints for the page are ignored: the chat is still worth showing.
	limit, _ := strconv.Atoi(c.Query("limit"))
	since := c.Query("before")
	before, _ := parseTime(&since)
	messages, err := h.Chats.Messages(c.Context(), club(c), user(c), c.Params("chatId"), before, limit)
	return answer(c, each(messages, func(m services.SignedMessage) dto.ClubChatMessageDto {
		return dto.ClubChatMessageDto{
			ID: m.ID, ChatID: m.Chat, SenderUserID: string(m.ChatMessage.Sender), SenderDisplayName: m.Sender.Name, SenderEmail: m.Sender.Email,
			Content: m.Content, CreatedAt: optionalTime(&m.CreatedAt),
		}
	}), err)
}

// PostClubChatMessage godoc
// @Summary  Append a message to a chat
// @Tags     messages
// @Accept   json
// @Param    clubId  path  string                       true  "Club ID"
// @Param    chatId  path  string                       true  "Chat ID"
// @Param    body    body  dto.ClubChatPostMessageDto   true  "Message payload"
// @Success  204
// @Router   /v1/clubs/{clubId}/messages/chats/{chatId} [post]
func (h Messaging) PostClubChatMessage(c fiber.Ctx) error {
	in, err := body[dto.ClubChatPostMessageDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Chats.Write(c.Context(), club(c), user(c), c.Params("chatId"), in.Content))
}

// MarkChatRead godoc
// @Summary  Mark a chat as read up to now
// @Tags     notifications
// @Param    clubId  path  string  true  "Club ID"
// @Param    chatId  path  string  true  "Chat ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/messages/chats/{chatId}/read [patch]
func (h Messaging) MarkChatRead(c fiber.Ctx) error {
	return noContent(c, h.Chats.MarkRead(c.Context(), club(c), user(c), c.Params("chatId")))
}

// GetUnreadSummary godoc
// @Summary  Total and per-club unread message counts for the current user
// @Tags     notifications
// @Produce  json
// @Success  200  {object} dto.UnreadSummaryDto
// @Router   /v1/notifications/unread-summary [get]
func (h Messaging) GetUnreadSummary(c fiber.Ctx) error {
	unread, err := h.Chats.Unread(c.Context(), user(c))
	total := 0
	for _, club := range unread {
		total += club.Messages
	}
	return answer(c, dto.UnreadSummaryDto{Total: total, ByClub: each(unread, func(u services.Unread) dto.UnreadByClubDto {
		return dto.UnreadByClubDto{ClubID: string(u.Club), ClubName: u.ClubName, Unread: u.Messages}
	})}, err)
}

// StreamNotifications godoc
// @Summary  Server-Sent Events stream of notifications for the current user
// @Tags     notifications
// @Produce  text/event-stream
// @Success  200
// @Router   /v1/notifications/stream [get]
func (h Messaging) StreamNotifications(c fiber.Ctx) error {
	news, unsubscribe := h.Live.Subscribe(user(c))
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	return c.SendStreamWriter(func(w *bufio.Writer) {
		defer unsubscribe()
		stream(w, news)
	})
}

// newsDto is what open pages get to know.
type newsDto struct {
	Type    domain.Type `json:"type"`
	ClubID  string      `json:"clubId"`
	ChatID  string      `json:"chatId,omitempty"`
	PostID  string      `json:"postId,omitempty"`
	EventID string      `json:"eventId,omitempty"`
	Preview string      `json:"preview,omitempty"`
}

const keepAlive = 25 * time.Second

// stream writes news until the page is closed, which only shows when writing fails.
func stream(w *bufio.Writer, news <-chan domain.News) {
	send := func(text string) bool {
		_, err := w.WriteString(text + "\n\n")
		return err == nil && w.Flush() == nil
	}
	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	for text := ": connected"; send(text); {
		select {
		case n, open := <-news:
			if !open {
				return
			}
			data, err := json.Marshal(newsDto{n.Type, string(n.Club), n.Chat, n.Post, string(n.Event), n.Preview})
			if err != nil {
				return
			}
			text = "data: " + string(data)
		case <-ticker.C:
			text = ": keepalive"
		}
	}
}

// GetPushKey godoc
// @Summary  Public key for subscribing to push notifications
// @Tags     push
// @Produce  json
// @Success  200  {object}  dto.PushKeyDto
// @Router   /v1/push/key [get]
func (h Messaging) GetPushKey(c fiber.Ctx) error {
	key, err := h.Push.PublicKey(c.Context())
	return answer(c, dto.PushKeyDto{PublicKey: key}, err)
}

// PutPushSubscription godoc
// @Summary  Store this device for push notifications or change its choices
// @Tags     push
// @Accept   json
// @Produce  json
// @Param    body  body  dto.PushSubscriptionPutDto  true  "Subscription"
// @Success  200  {object}  dto.PushSubscriptionDto
// @Router   /v1/push/subscriptions [put]
func (h Messaging) PutPushSubscription(c fiber.Ctx) error {
	in, err := body[dto.PushSubscriptionPutDto](c)
	if err != nil {
		return err
	}
	id, err := h.Push.Subscribe(c.Context(), domain.Device{
		User: user(c), Endpoint: in.Endpoint, P256dh: in.P256dh, Auth: in.Auth, Language: in.Language, Events: in.Events, Messages: in.Messages,
	})
	return answer(c, dto.PushSubscriptionDto{ID: id}, err)
}

// DeletePushSubscription godoc
// @Summary  Stop push notifications on a device
// @Tags     push
// @Param    id  path  string  true  "ID from storing the device"
// @Success  204
// @Router   /v1/push/subscriptions/{id} [delete]
func (h Messaging) DeletePushSubscription(c fiber.Ctx) error {
	return noContent(c, h.Push.Unsubscribe(c.Context(), user(c), c.Params("id")))
}
