package persistence

import (
	"context"
	"database/sql"
	"errors"

	"api_go/kernel"
	"api_go/library/domain"
	"api_go/library/persistence/sqlc"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Authors struct{ db *sql.DB }

var _ domain.Authors = Authors{}

func NewAuthors(db *sql.DB) Authors { return Authors{db} }

func toAuthor(row sqlc.Author) domain.Author {
	return domain.Author{
		ID: row.ID, Name: row.Name.String, Extra: row.ExtraInformation.String, Wikidata: row.WikidataID.String,
		Born: yearPtr(row.BirthYear), Died: yearPtr(row.DeathYear),
	}
}

func toAuthors(rows []sqlc.Author, err error) ([]domain.Author, error) {
	authors := make([]domain.Author, 0, len(rows))
	for _, row := range rows {
		authors = append(authors, toAuthor(row))
	}
	return authors, err
}

func (r Authors) Get(ctx context.Context, owner kernel.UserID, id string) (domain.Author, error) {
	row, err := sqlc.New(r.db).GetAuthor(ctx, sqlc.GetAuthorParams{ID: id, UserIDFk: sqlnull.Text(owner)})
	return toAuthor(row), or(err, domain.ErrAuthorNotFound)
}

func (r Authors) Find(ctx context.Context, owner kernel.UserID, ids []string) ([]domain.Author, error) {
	return toAuthors(sqlc.New(r.db).FindAuthors(ctx, sqlc.FindAuthorsParams{UserIDFk: sqlnull.Text(owner), Ids: ids}))
}

func (r Authors) All(ctx context.Context, owner kernel.UserID) ([]domain.Author, error) {
	return toAuthors(sqlc.New(r.db).ListAuthors(ctx, sqlnull.Text(owner)))
}

func (r Authors) Search(ctx context.Context, owner kernel.UserID, text string, page int) ([]domain.Author, int, error) {
	queries := sqlc.New(r.db)
	total, err := queries.CountAuthors(ctx, sqlc.CountAuthorsParams{Owner: sqlnull.Text(owner), Text: text})
	if err != nil {
		return nil, 0, err
	}
	authors, err := toAuthors(queries.SearchAuthors(ctx, sqlc.SearchAuthorsParams{
		Owner: sqlnull.Text(owner), Text: text, Limit: domain.PageSize, Offset: offset(page),
	}))
	return authors, int(total), err
}

func (r Authors) Suggest(ctx context.Context, owner kernel.UserID, text string) ([]domain.Author, error) {
	return toAuthors(sqlc.New(r.db).SuggestAuthors(ctx, sqlc.SuggestAuthorsParams{Owner: sqlnull.Text(owner), Text: text}))
}

func (r Authors) ByName(ctx context.Context, owner kernel.UserID, name string) ([]domain.Author, error) {
	return toAuthors(sqlc.New(r.db).ListAuthorsNamed(ctx, sqlc.ListAuthorsNamedParams{UserIDFk: sqlnull.Text(owner), Name: sqlnull.Text(name)}))
}

func (r Authors) ByWikidata(ctx context.Context, owner kernel.UserID, id string) (*domain.Author, error) {
	row, err := sqlc.New(r.db).GetAuthorByWikidata(ctx, sqlc.GetAuthorByWikidataParams{UserIDFk: sqlnull.Text(owner), WikidataID: sqlnull.Text(id)})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	author := toAuthor(row)
	return &author, err
}

func unique(err error) error {
	if mysqltx.IsDuplicate(err) {
		return domain.ErrAuthorExists
	}
	return err
}

func (r Authors) Create(ctx context.Context, owner kernel.UserID, author domain.Author) error {
	return unique(sqlc.New(r.db).CreateAuthor(ctx, sqlc.CreateAuthorParams{
		ID: author.ID, UserIDFk: sqlnull.Text(owner), Name: sqlnull.TextOf(&author.Name), ExtraInformation: sqlnull.TextOf(&author.Extra),
		WikidataID: sqlnull.Text(author.Wikidata), BirthYear: year(author.Born), DeathYear: year(author.Died),
	}))
}

func (r Authors) Change(ctx context.Context, owner kernel.UserID, author domain.Author) error {
	return unique(sqlc.New(r.db).UpdateAuthor(ctx, sqlc.UpdateAuthorParams{
		ID: author.ID, UserIDFk: sqlnull.Text(owner), Name: sqlnull.TextOf(&author.Name), ExtraInformation: sqlnull.TextOf(&author.Extra),
		WikidataID: sqlnull.Text(author.Wikidata), BirthYear: year(author.Born), DeathYear: year(author.Died),
	}))
}

// Delete takes along what the author composed. What the author only arranged stays.
func (r Authors) Delete(ctx context.Context, owner kernel.UserID, id string) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		notes, err := queries.ListNotesOfAuthor(ctx, sqlc.ListNotesOfAuthorParams{Owner: sqlnull.Text(owner), Author: sqlnull.Text(id)})
		if err != nil {
			return err
		}
		var composed []string
		for _, note := range notes {
			if note.ComposerIDFk.String == id {
				composed = append(composed, note.ID)
			}
		}
		if err := queries.RemoveFromConcerts(ctx, composed); err != nil {
			return err
		}
		if err := queries.DeleteNotesComposedBy(ctx, sqlc.DeleteNotesComposedByParams{ComposerIDFk: sqlnull.Text(id), UserIDFk: sqlnull.Text(owner)}); err != nil {
			return err
		}
		if err := queries.ForgetArranger(ctx, sqlc.ForgetArrangerParams{ArrangerIDFk: sqlnull.Text(id), UserIDFk: sqlnull.Text(owner)}); err != nil {
			return err
		}
		return queries.DeleteAuthor(ctx, sqlc.DeleteAuthorParams{ID: id, UserIDFk: sqlnull.Text(owner)})
	})
}

type Concerts struct{ db *sql.DB }

var _ domain.Concerts = Concerts{}

func NewConcerts(db *sql.DB) Concerts { return Concerts{db} }

func toConcert(row sqlc.Concert) domain.Concert {
	return domain.Concert{
		ID: row.ID, Owner: kernel.UserID(row.UserIDFk.String), Title: row.Title.String, Description: row.Description.String,
		Location: row.Location.String, Hints: row.Hints.String, Due: row.DueDate.Time,
	}
}

func (r Concerts) Get(ctx context.Context, owner kernel.UserID, id string) (domain.Concert, error) {
	queries := sqlc.New(r.db)
	row, err := queries.GetConcert(ctx, sqlc.GetConcertParams{ID: id, UserIDFk: sqlnull.Text(owner)})
	if err != nil {
		return domain.Concert{}, or(err, domain.ErrConcertNotFound)
	}
	concert := toConcert(row)
	notes, err := queries.ListConcertNotes(ctx, id)
	for _, note := range notes {
		concert.Program = append(concert.Program, kernel.NoteID(note))
	}
	return concert, err
}

func (r Concerts) List(ctx context.Context, owner kernel.UserID) ([]domain.Concert, error) {
	rows, err := sqlc.New(r.db).ListConcerts(ctx, sqlnull.Text(owner))
	concerts := make([]domain.Concert, 0, len(rows))
	for _, row := range rows {
		concerts = append(concerts, toConcert(row))
	}
	return concerts, err
}

func storeProgram(ctx context.Context, queries *sqlc.Queries, concert domain.Concert) error {
	if err := queries.DeleteConcertNotes(ctx, concert.ID); err != nil {
		return err
	}
	for i, note := range concert.Program {
		place := i + 1
		if err := queries.AddConcertNote(ctx, sqlc.AddConcertNoteParams{ConcertIDFk: concert.ID, NoteIDFk: string(note), PlaceInConcert: sqlnull.Int(&place)}); err != nil {
			return err
		}
	}
	return nil
}

func (r Concerts) Create(ctx context.Context, concert domain.Concert) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.CreateConcert(ctx, sqlc.CreateConcertParams{
			ID: concert.ID, UserIDFk: sqlnull.Text(concert.Owner), Title: sqlnull.Text(concert.Title), Description: sqlnull.Text(concert.Description),
			Location: sqlnull.Text(concert.Location), Hints: sqlnull.Text(concert.Hints), DueDate: sqlnull.Time(&concert.Due),
		}); err != nil {
			return err
		}
		return storeProgram(ctx, queries, concert)
	})
}

func (r Concerts) Change(ctx context.Context, concert domain.Concert) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.UpdateConcert(ctx, sqlc.UpdateConcertParams{
			ID: concert.ID, UserIDFk: sqlnull.Text(concert.Owner), Title: sqlnull.Text(concert.Title), Description: sqlnull.Text(concert.Description),
			Location: sqlnull.Text(concert.Location), Hints: sqlnull.Text(concert.Hints), DueDate: sqlnull.Time(&concert.Due),
		}); err != nil {
			return err
		}
		return storeProgram(ctx, queries, concert)
	})
}

func (r Concerts) Delete(ctx context.Context, owner kernel.UserID, id string) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.DeleteConcertNotes(ctx, id); err != nil {
			return err
		}
		return queries.DeleteConcert(ctx, sqlc.DeleteConcertParams{ID: id, UserIDFk: sqlnull.Text(owner)})
	})
}
