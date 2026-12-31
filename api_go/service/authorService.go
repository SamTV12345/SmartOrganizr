package service

import (
	"api_go/constants"
	"api_go/controllers/dto"
	"api_go/db"
	"api_go/mappers"
	"api_go/models"
	"context"
	"database/sql"
	"github.com/google/uuid"
)

type AuthorService struct {
	Queries     *db.Queries
	Ctx         context.Context
	NoteService NoteService
	UserService UserService
}

func (a *AuthorService) LoadAllAuthors(userId string) ([]models.Author, error) {
	authorsDB, err := a.Queries.FindAllAuthorsByCreatorUnpaged(a.Ctx, db.NewSQLNullString(userId))
	var modelAuthors = make([]models.Author, 0)
	if err != nil {
		return nil, err
	}
	for _, author := range authorsDB {
		var authorModel = mappers.ConvertAuthorFromEntity(author)
		modelAuthors = append(modelAuthors, authorModel)
	}

	return modelAuthors, nil
}

func (a *AuthorService) LoadAuthorById(authorId string, userId string) (models.Author, error) {
	authorDB, err := a.Queries.FindAuthorById(a.Ctx, db.FindAuthorByIdParams{
		ID:       authorId,
		UserIDFk: db.NewSQLNullString(userId),
	})
	if err != nil {
		return models.Author{}, err
	}
	var authorModel = mappers.ConvertAuthorFromEntity(authorDB)
	return authorModel, nil
}

func (a *AuthorService) FindByCreatorAndSearchText(userId string, nameStr string) ([]models.Author, error) {
	var authorsDb, err = a.Queries.FindAllAuthorsByCreatorAndSearchText(context.Background(), db.FindAllAuthorsByCreatorAndSearchTextParams{
		UserIDFk: db.NewSQLNullString(userId),
		CONCAT:   nameStr,
		CONCAT_2: nameStr,
	})
	if err != nil {
		return nil, err
	}

	var modelAuthors = make([]models.Author, 0)
	for _, author := range authorsDb {
		var authorModel = mappers.ConvertAuthorFromEntity(author)
		modelAuthors = append(modelAuthors, authorModel)
	}
	return modelAuthors, nil
}

func (a *AuthorService) CountFindByCreatorAndSearchText(userId string, nameStr string) (*int, error) {
	var authorCount, err = a.Queries.CountFindAllAuthorsByCreatorAndSearchText(context.Background(), db.CountFindAllAuthorsByCreatorAndSearchTextParams{
		UserIDFk: sql.NullString{
			String: userId,
		},
		CONCAT:   nameStr,
		CONCAT_2: nameStr,
	})
	if err != nil {
		return nil, err
	}

	var authorCountInt = int(authorCount)
	return &authorCountInt, nil
}

func (a *AuthorService) FindAllByCreator(userId string, page int) ([]models.Author, error) {
	var authorsDb, err = a.Queries.FindAllAuthorsByCreator(a.Ctx, db.FindAllAuthorsByCreatorParams{
		Limit:    constants.CurrentPageSize,
		Offset:   int32(constants.CurrentPageSize * page),
		UserIDFk: db.NewSQLNullString(userId),
	})
	if err != nil {
		return nil, err
	}

	var modelAuthors = make([]models.Author, 0)
	for _, author := range authorsDb {
		var authorModel = mappers.ConvertAuthorFromEntity(author)
		modelAuthors = append(modelAuthors, authorModel)
	}
	return modelAuthors, nil
}

func (a *AuthorService) CountFindAllByCreator(userId string) (*int, error) {
	var authorCount, err = a.Queries.CountFindAllAuthorsByCreator(a.Ctx, sql.NullString{
		String: userId,
		Valid:  true,
	})
	if err != nil {
		return nil, err
	}

	var authorCountInt = int(authorCount)
	return &authorCountInt, nil
}

func (a *AuthorService) CreateAuthor(author dto.AuthorCreateDto, userId string) (models.Author, error) {
	var authorId, _ = uuid.NewRandom()
	var _, err = a.Queries.CreateAuthor(context.Background(), db.CreateAuthorParams{
		Name:             db.NewSQLNullString(author.Name),
		ExtraInformation: db.NewSQLNullString(author.ExtraInformation),
		UserIDFk:         db.NewSQLNullString(userId),
		ID:               authorId.String(),
		WikidataID:       db.NewNullableSQLString(author.WikidataID),
		BirthYear:        nullInt16FromPtr(author.BirthYear),
		DeathYear:        nullInt16FromPtr(author.DeathYear),
	})
	if err != nil {
		return models.Author{}, err
	}
	var authorSaved, _ = a.Queries.FindAuthorById(context.Background(), db.FindAuthorByIdParams{
		UserIDFk: sql.NullString{
			String: userId,
			Valid:  true,
		},
		ID: authorId.String(),
	})
	var authorModel = mappers.ConvertAuthorFromEntity(authorSaved)
	return authorModel, nil
}

func (a *AuthorService) DeleteAuthor(authorId string, userId string) error {
	var notes, err = a.FindAllNotesByAuthor(userId, authorId)
	if err != nil {
		return nil
	}

	for _, note := range *notes {
		var err = a.NoteService.DeleteNote(userId, note.Id)
		if err != nil {
			return err
		}
	}

	err = a.Queries.DeleteAuthor(context.Background(), db.DeleteAuthorParams{
		ID: authorId,
		UserIDFk: sql.NullString{
			String: userId,
			Valid:  true,
		},
	})
	return err
}

func (a *AuthorService) FindAllNotesByAuthor(userId string, authorId string) (*[]models.Note, error) {
	var notes, err = a.Queries.FindAllNotesByAuthor(context.Background(), db.FindAllNotesByAuthorParams{
		UserIDFk:     db.NewSQLNullString(userId),
		ComposerIDFk: db.NewSQLNullString(authorId),
	})

	if err != nil {
		return nil, err
	}

	var user, errUserSearch = a.UserService.LoadUser(userId)
	if errUserSearch != nil {
		return nil, err
	}

	var author, errAuthorSearch = a.FindAuthorByIdAndUser(authorId, userId)

	if errAuthorSearch != nil {
		return nil, err
	}

	var modelAuthors = make([]models.Note, 0)
	for _, note := range notes {
		var convertedNote = db.ConvertNoteEntityToDBVersion(note)
		var noteModel = mappers.ConvertNoteFromEntity(convertedNote, *user, author, nil)
		noteModel.Arranger = a.NoteService.loadArrangerModel(note, userId)
		modelAuthors = append(modelAuthors, noteModel)
	}
	return &modelAuthors, nil
}

func (a *AuthorService) FindAuthorByIdAndUser(authorId string, userId string) (models.Author, error) {
	var author, err = a.Queries.FindAuthorById(context.Background(), db.FindAuthorByIdParams{
		ID: authorId,
		UserIDFk: sql.NullString{
			String: userId,
			Valid:  true,
		},
	})
	if err != nil {
		return models.Author{}, err
	}
	var authorModel = mappers.ConvertAuthorFromEntity(author)
	return authorModel, nil
}

func nullInt16FromPtr(v *int16) sql.NullInt16 {
	if v == nil {
		return sql.NullInt16{}
	}
	return sql.NullInt16{Int16: *v, Valid: true}
}

func (a *AuthorService) UpdateAuthor(authorPatchDto dto.AuthorPatchDto, userId string, authorId string) (models.Author, error) {
	err := a.Queries.UpdateAuthor(context.Background(), db.UpdateAuthorParams{
		ID:               authorId,
		ExtraInformation: db.NewSQLNullString(authorPatchDto.ExtraInformation),
		Name:             db.NewSQLNullString(authorPatchDto.Name),
		UserIDFk:         db.NewSQLNullString(userId),
		WikidataID:       db.NewNullableSQLString(authorPatchDto.WikidataID),
		BirthYear:        nullInt16FromPtr(authorPatchDto.BirthYear),
		DeathYear:        nullInt16FromPtr(authorPatchDto.DeathYear),
	})
	if err != nil {
		return models.Author{}, err
	}
	var author, errFetching = a.Queries.FindAuthorById(context.Background(), db.FindAuthorByIdParams{
		ID:       authorId,
		UserIDFk: db.NewSQLNullString(userId),
	})
	if errFetching != nil {
		return models.Author{}, errFetching
	}
	var authorModel = mappers.ConvertAuthorFromEntity(author)
	return authorModel, nil
}

// AutocompleteLocalAuthors returns the user's authors whose name contains the
// term. Results are intentionally bounded (LIMIT 10 in SQL) so the response is
// small enough for a debounced live dropdown.
func (a *AuthorService) AutocompleteLocalAuthors(userId, term string) []dto.AutocompleteAuthor {
	rows, err := a.Queries.FindAuthorsByUserAndNameLike(a.Ctx, db.FindAuthorsByUserAndNameLikeParams{
		UserIDFk: db.NewSQLNullString(userId),
		Term:     term,
	})
	if err != nil {
		return []dto.AutocompleteAuthor{}
	}
	out := make([]dto.AutocompleteAuthor, 0, len(rows))
	for _, r := range rows {
		ac := dto.AutocompleteAuthor{
			ID:         r.ID,
			Name:       r.Name.String,
			WikidataID: r.WikidataID.String,
		}
		if r.BirthYear.Valid {
			v := r.BirthYear.Int16
			ac.BirthYear = &v
		}
		if r.DeathYear.Valid {
			v := r.DeathYear.Int16
			ac.DeathYear = &v
		}
		out = append(out, ac)
	}
	return out
}

// LinkWikidataIdToAuthor patches an existing author with a Wikidata QID
// (and the wikidata-sourced lifespan fields). Used by the conflict-resolution
// "Link existing" flow after the user confirms two records are the same person.
func (a *AuthorService) LinkWikidataIdToAuthor(userId, authorId string, w WikidataAuthor) (models.Author, error) {
	existing, err := a.LoadAuthorById(authorId, userId)
	if err != nil {
		return models.Author{}, err
	}
	if existing.WikidataID == "" {
		existing.WikidataID = w.WikidataID
	}
	if existing.BirthYear == nil {
		existing.BirthYear = w.BirthYear
	}
	if existing.DeathYear == nil {
		existing.DeathYear = w.DeathYear
	}
	return a.UpdateAuthor(dto.AuthorPatchDto{
		Name:             existing.Name,
		ExtraInformation: existing.ExtraInformation,
		WikidataID:       existing.WikidataID,
		BirthYear:        existing.BirthYear,
		DeathYear:        existing.DeathYear,
	}, userId, authorId)
}
