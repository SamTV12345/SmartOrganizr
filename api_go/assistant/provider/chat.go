package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"

	"api_go/assistant/domain"
	"api_go/assistant/services"
)

var _ services.Model = (*Client)(nil)

// streaming has no timeout of its own, which would also cut off long answers. The context
// of a request ends it.
var streaming = &http.Client{}

// message, call and function are what the API of OpenAI calls them.
type message struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCalls  []call `json:"tool_calls,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
	Name       string `json:"name,omitempty"`
}

type call struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function function `json:"function"`
}

type function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

func toMessages(messages []domain.Message) []message {
	converted := make([]message, 0, len(messages))
	for _, m := range messages {
		out := message{Role: string(m.Role), Content: m.Content, ToolCallID: m.CallID, Name: m.Tool}
		for _, wanted := range m.Calls {
			out.ToolCalls = append(out.ToolCalls, call{ID: wanted.ID, Type: "function", Function: function{wanted.Tool, wanted.Arguments}})
		}
		converted = append(converted, out)
	}
	return converted
}

func (s *Client) Answer(ctx context.Context, messages []domain.Message, tools []map[string]any, onText func(string)) (string, []domain.Call, error) {
	body, err := json.Marshal(map[string]any{
		"model": s.Model, "messages": toMessages(messages), "tools": tools, "tool_choice": "auto", "temperature": 0.2, "stream": true,
	})
	if err != nil {
		return "", nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+s.Token)
	request.Header.Set("Accept", "text/event-stream")
	response, err := streaming.Do(request)
	if err != nil {
		return "", nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		problem, _ := io.ReadAll(io.LimitReader(response.Body, 500))
		return "", nil, fmt.Errorf("AI provider returned %d: %s", response.StatusCode, problem)
	}
	return read(response.Body, onText)
}

// chunk is a piece of an answer. A call may come in several pieces.
type chunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				Index int `json:"index"`
				call
			} `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

const maxLine = 1 << 20

func read(body io.Reader, onText func(string)) (string, []domain.Call, error) {
	var text strings.Builder
	calls := map[int]*domain.Call{}
	lines := bufio.NewScanner(body)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		data, isData := strings.CutPrefix(strings.TrimSpace(lines.Text()), "data:")
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			break
		}
		var piece chunk
		if !isData || json.Unmarshal([]byte(data), &piece) != nil || len(piece.Choices) == 0 {
			continue
		}
		delta := piece.Choices[0].Delta
		if delta.Content != "" {
			text.WriteString(delta.Content)
			onText(delta.Content)
		}
		for _, part := range delta.ToolCalls {
			if calls[part.Index] == nil {
				calls[part.Index] = &domain.Call{}
			}
			wanted := calls[part.Index]
			if part.ID != "" {
				wanted.ID = part.ID
			}
			if part.Function.Name != "" {
				wanted.Tool = part.Function.Name
			}
			wanted.Arguments += part.Function.Arguments
		}
	}
	var ordered []domain.Call
	for _, i := range slices.Sorted(maps.Keys(calls)) {
		ordered = append(ordered, *calls[i])
	}
	return text.String(), ordered, lines.Err()
}
