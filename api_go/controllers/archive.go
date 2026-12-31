package controllers

import (
	"api_go/archive/domain"
	"api_go/archive/services"
	"api_go/controllers/dto"
	"api_go/kernel"
	sheets "api_go/sheets/services"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Archive is the HTTP side of a club's sheet music. The answers also say which parts have
// notes, which only the sheets context knows.
type Archive struct {
	Scores *services.Scores
	Notes  *sheets.Notes
}

func score(c fiber.Ctx) kernel.ScoreID { return kernel.ScoreID(c.Params("scoreId")) }

func part(c fiber.Ctx) kernel.PartID { return kernel.PartID(c.Params("partId")) }

func scoreDto(s domain.Score) dto.ClubScoreDto {
	return dto.ClubScoreDto{
		ID: string(s.ID), Title: s.Title, Composer: optional(s.Composer), Arranger: optional(s.Arranger),
		PartCount: s.PartCount, CreatedAt: s.CreatedAt.Format(time.RFC3339),
	}
}

func (h Archive) send(c fiber.Ctx, detail services.Detail, err error) error {
	if err != nil {
		return problem(c, err)
	}
	ids := each(detail.Parts, func(p domain.Part) kernel.PartID { return p.ID })
	read, err := h.Notes.OfParts(c.Context(), ids)
	out := scoreDto(detail.Score)
	out.CanReadNotes = h.Notes.Available()
	out.Parts = each(detail.Parts, func(p domain.Part) dto.ClubScorePartDto {
		return dto.ClubScorePartDto{
			ID: string(p.ID), ScoreID: string(p.Score), Name: p.Name, SectionID: optional(p.Section), SectionName: optional(detail.Sections[p.Section]),
			Position: p.Position, SizeBytes: p.Size, HasNotes: read[p.ID].HasNotes, NotesStatus: string(read[p.ID].Status),
		}
	})
	return answer(c, out, err)
}

func scoreFrom(c fiber.Ctx) (domain.Score, error) {
	in, err := body[dto.ClubScorePostDto](c)
	return domain.Score{ID: score(c), Club: club(c), Title: in.Title, Composer: valueOf(in.Composer), Arranger: valueOf(in.Arranger)}, err
}

// ListClubScores godoc
// @Summary  List the club's sheet music archive
// @Tags     club-scores
// @Produce  json
// @Param    clubId  path  string  true  "Club ID"
// @Success  200     {array}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores [get]
func (h Archive) ListClubScores(c fiber.Ctx) error {
	scores, err := h.Scores.List(c.Context(), club(c), user(c))
	return answer(c, each(scores, scoreDto), err)
}

// CreateClubScore godoc
// @Summary  Add a piece to the club's sheet music archive
// @Tags     club-scores
// @Accept   json
// @Produce  json
// @Param    clubId  path  string                true  "Club ID"
// @Param    body    body  dto.ClubScorePostDto  true  "Score"
// @Success  200     {object}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores [post]
func (h Archive) CreateClubScore(c fiber.Ctx) error {
	in, err := scoreFrom(c)
	if err != nil {
		return err
	}
	detail, err := h.Scores.Create(c.Context(), user(c), in)
	return h.send(c, detail, err)
}

// GetClubScore godoc
// @Summary  Get a score with its parts
// @Tags     club-scores
// @Produce  json
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Success  200      {object}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores/{scoreId} [get]
func (h Archive) GetClubScore(c fiber.Ctx) error {
	detail, err := h.Scores.Get(c.Context(), club(c), user(c), score(c))
	return h.send(c, detail, err)
}

// UpdateClubScore godoc
// @Summary  Update title, composer and arranger of a score
// @Tags     club-scores
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                true  "Club ID"
// @Param    scoreId  path  string                true  "Score ID"
// @Param    body     body  dto.ClubScorePostDto  true  "Score"
// @Success  200      {object}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores/{scoreId} [put]
func (h Archive) UpdateClubScore(c fiber.Ctx) error {
	in, err := scoreFrom(c)
	if err != nil {
		return err
	}
	detail, err := h.Scores.Change(c.Context(), user(c), in)
	return h.send(c, detail, err)
}

// DeleteClubScore godoc
// @Summary  Delete a score and all its parts
// @Tags     club-scores
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/scores/{scoreId} [delete]
func (h Archive) DeleteClubScore(c fiber.Ctx) error {
	return noContent(c, h.Scores.Delete(c.Context(), club(c), user(c), score(c)))
}

// AddClubScorePart godoc
// @Summary  Upload a part (Stimme) PDF for a score
// @Tags     club-scores
// @Accept   multipart/form-data
// @Produce  json
// @Param    clubId     path      string  true   "Club ID"
// @Param    scoreId    path      string  true   "Score ID"
// @Param    file       formData  file    true   "Part PDF"
// @Param    name       formData  string  true   "Part name, e.g. 2. Klarinette in B"
// @Param    sectionId  formData  string  false  "Section (Register) the part belongs to"
// @Success  200        {object}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts [post]
func (h Archive) AddClubScorePart(c fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return badRequest(errors.New("no file provided"))
	}
	if header.Size > maxPartSize {
		return fiber.NewError(fiber.StatusRequestEntityTooLarge, "file exceeds the 25 MB limit")
	}
	content, err := readUpload(header)
	if err != nil {
		return problem(c, err)
	}
	added := domain.Part{Score: score(c), Name: c.FormValue("name"), Section: kernel.SectionID(strings.TrimSpace(c.FormValue("sectionId")))}
	detail, err := h.Scores.AddPart(c.Context(), club(c), user(c), added, content)
	return h.send(c, detail, err)
}

const maxPartSize = 25 << 20

// UpdateClubScorePart godoc
// @Summary  Rename a part or move it to another section
// @Tags     club-scores
// @Accept   json
// @Produce  json
// @Param    clubId   path  string                     true  "Club ID"
// @Param    scoreId  path  string                     true  "Score ID"
// @Param    partId   path  string                     true  "Part ID"
// @Param    body     body  dto.ClubScorePartPatchDto  true  "Part"
// @Success  200      {object}  dto.ClubScoreDto
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId} [patch]
func (h Archive) UpdateClubScorePart(c fiber.Ctx) error {
	in, err := body[dto.ClubScorePartPatchDto](c)
	if err != nil {
		return err
	}
	changed := domain.Part{ID: part(c), Score: score(c), Name: in.Name, Section: kernel.SectionID(strings.TrimSpace(valueOf(in.SectionID)))}
	detail, err := h.Scores.ChangePart(c.Context(), club(c), user(c), changed)
	return h.send(c, detail, err)
}

// DeleteClubScorePart godoc
// @Summary  Delete a part
// @Tags     club-scores
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Success  204
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId} [delete]
func (h Archive) DeleteClubScorePart(c fiber.Ctx) error {
	return noContent(c, h.Scores.DeletePart(c.Context(), club(c), user(c), score(c), part(c)))
}

// GetClubScorePartPDF godoc
// @Summary  Download a part's PDF (any club member)
// @Tags     club-scores
// @Produce  application/pdf
// @Param    clubId   path  string  true  "Club ID"
// @Param    scoreId  path  string  true  "Score ID"
// @Param    partId   path  string  true  "Part ID"
// @Success  200
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/parts/{partId}/pdf [get]
func (h Archive) GetClubScorePartPDF(c fiber.Ctx) error {
	content, err := h.Scores.PDF(c.Context(), club(c), user(c), score(c), part(c))
	if err != nil {
		return problem(c, err)
	}
	c.Set(fiber.HeaderContentType, "application/pdf")
	return c.Send(content)
}

// ChooseClubScorePart godoc
// @Summary  Remember which part the caller plays for a score
// @Tags     club-scores
// @Accept   json
// @Param    clubId   path  string                      true  "Club ID"
// @Param    scoreId  path  string                      true  "Score ID"
// @Param    body     body  dto.ClubScorePartChoiceDto  true  "Chosen part"
// @Success  204
// @Router   /v1/clubs/{clubId}/scores/{scoreId}/choice [put]
func (h Archive) ChooseClubScorePart(c fiber.Ctx) error {
	in, err := body[dto.ClubScorePartChoiceDto](c)
	if err != nil {
		return err
	}
	return noContent(c, h.Scores.Choose(c.Context(), club(c), user(c), score(c), kernel.PartID(in.PartID)))
}
