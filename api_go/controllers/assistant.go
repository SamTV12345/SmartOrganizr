package controllers

import (
	"api_go/assistant/domain"
	"api_go/assistant/services"
	"api_go/controllers/dto"
	"bufio"
	"context"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Assistant is the HTTP side of the AI.
type Assistant struct{ Chat *services.Chat }

type aiChatSessionDto struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func sessionDto(s domain.Session) aiChatSessionDto {
	return aiChatSessionDto{ID: s.ID, Title: s.Title, UpdatedAt: s.UpdatedAt}
}

type aiChatMessageDto struct {
	ID        int64     `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type aiChatMessageRequest struct {
	Message string `json:"message"`
}

// IdentifyMusicRequest carries a base64 image and an optional mime hint.
type IdentifyMusicRequest struct {
	ImageBase64 string `json:"imageBase64" validate:"required"`
	MimeType    string `json:"mimeType,omitempty"` // optional; defaults to image/jpeg
}

// GetAiChatSessions godoc
func (h Assistant) GetAiChatSessions(c fiber.Ctx) error {
	sessions, err := h.Chat.List(c.Context(), user(c))
	return answer(c, each(sessions, sessionDto), err)
}

// PostAiChatSession godoc
func (h Assistant) PostAiChatSession(c fiber.Ctx) error {
	session, err := h.Chat.Start(c.Context(), user(c))
	return answer(c, sessionDto(session), err)
}

// GetAiChatMessages godoc
func (h Assistant) GetAiChatMessages(c fiber.Ctx) error {
	messages, err := h.Chat.Messages(c.Context(), user(c), c.Params("sessionId"))
	return answer(c, each(messages, func(m domain.Message) aiChatMessageDto {
		return aiChatMessageDto{ID: m.ID, Role: string(m.Role), Content: m.Content, CreatedAt: m.CreatedAt}
	}), err)
}

// DeleteAiChatSession godoc
func (h Assistant) DeleteAiChatSession(c fiber.Ctx) error {
	return answer(c, fiber.Map{"ok": true}, h.Chat.Delete(c.Context(), user(c), c.Params("sessionId")))
}

// PostAiChatMessage godoc
func (h Assistant) PostAiChatMessage(c fiber.Ctx) error {
	in, err := body[aiChatMessageRequest](c)
	if err != nil {
		return err
	}
	answering, err := h.Chat.Ask(c.Context(), user(c), c.Params("sessionId"), in.Message)
	if err != nil {
		return problem(c, err)
	}
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	return c.SendStreamWriter(func(w *bufio.Writer) {
		// Writing fails when somebody closes the page; then nobody needs the answer.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		emit := func(event services.Event) {
			data, err := json.Marshal(event.Data)
			if err != nil {
				return
			}
			if _, err := w.WriteString("event: " + event.Type + "\ndata: " + string(data) + "\n\n"); err != nil || w.Flush() != nil {
				cancel()
			}
		}
		if answering.Run(ctx, emit) != nil {
			emit(services.Event{Type: "error", Data: map[string]any{"message": "AI request failed"}})
			return
		}
		emit(services.Event{Type: "done", Data: map[string]any{}})
	})
}

// PostIdentifyMusic godoc
// @Summary  Identify a piece of music from a photo using Infomaniak AI
// @Tags     ai
// @Accept   json
// @Produce  json
// @Param    body  body  IdentifyMusicRequest  true  "Image to identify"
// @Success  200   {object}  dto.MusicIdentification
// @Failure  503   {object}  map[string]string  "AI service not configured"
// @Failure  502   {object}  map[string]string  "AI upstream error"
// @Router   /v1/ai/identify-music [post]
func (h Assistant) PostIdentifyMusic(c fiber.Ctx) error {
	in, err := body[IdentifyMusicRequest](c)
	if err != nil {
		return err
	}
	found, err := h.Chat.Identify(c.Context(), in.ImageBase64, in.MimeType)
	return answer(c, dto.MusicIdentification(found), err)
}
