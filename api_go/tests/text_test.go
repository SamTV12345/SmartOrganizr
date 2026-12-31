package tests

import (
	"api_go/controllers/dto"
	"api_go/sheets/domain"
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type photoReader func(file []byte) ([]domain.TextLine, error)

func (r photoReader) ReadText(_ context.Context, file []byte) ([]domain.TextLine, error) {
	return r(file)
}

func postPhoto(t *testing.T, app *fiber.App, content string) *http.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "photo")
	_, _ = io.WriteString(part, content)
	form.Close()
	req, _ := http.NewRequest("POST", "http://localhost/api/v1/text", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestReadTextFromPhoto(t *testing.T) {
	if res := postPhoto(t, SetupTest(t), jpegPage); res.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("no networks: %d", res.StatusCode)
	}

	t.Cleanup(func() { outside.Text = nil })
	var problem error
	outside.Text = photoReader(func(file []byte) ([]domain.TextLine, error) {
		if string(file) != jpegPage {
			t.Errorf("got %q", file)
		}
		return []domain.TextLine{{Text: "Böhmischer Traum", Confidence: 0.99, X: 0.2, Y: 0.1, Width: 0.6, Height: 0.03}}, problem
	})
	app := SetupTest(t)
	text := decodeJSON[dto.TextDto](t, postPhoto(t, app, jpegPage), http.StatusOK)
	if len(text.Lines) != 1 || text.Lines[0].Text != "Böhmischer Traum" || text.Lines[0].Height != 0.03 {
		t.Errorf("%+v", text)
	}
	if res := postPhoto(t, app, "just text"); res.StatusCode != http.StatusBadRequest {
		t.Errorf("wrong file type: %d", res.StatusCode)
	}
	problem = errors.New("strange image")
	if res := postPhoto(t, app, jpegPage); res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("failure: %d", res.StatusCode)
	}
}
