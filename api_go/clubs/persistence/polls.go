package persistence

import (
	"context"
	"database/sql"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Polls struct{ db *sql.DB }

var _ domain.Polls = Polls{}

func NewPolls(db *sql.DB) Polls { return Polls{db} }

func (r Polls) withOptions(ctx context.Context, rows []sqlc.ClubPoll, viewer kernel.UserID) ([]domain.Poll, error) {
	polls := make([]domain.Poll, len(rows))
	if len(rows) == 0 {
		return polls, nil
	}
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		polls[i] = domain.Poll{
			ID: row.ID, Club: kernel.ClubID(row.ClubID), Question: row.Question, Multiple: row.MultipleChoice, Closed: row.Closed,
			ClosesAt: sqlnull.TimePtr(row.ClosesAt), CreatedBy: kernel.UserID(row.CreatedByUserID), CreatedAt: row.CreatedAt,
		}
	}
	options, err := sqlc.New(r.db).ListPollOptions(ctx, sqlc.ListPollOptionsParams{Viewer: string(viewer), Polls: ids})
	if err != nil {
		return nil, err
	}
	byPoll := map[string][]domain.Option{}
	for _, option := range options {
		byPoll[option.PollID] = append(byPoll[option.PollID], domain.Option{
			ID: option.ID, Label: option.Label, Position: int(option.Position), Votes: int(option.Votes), Chosen: option.Chosen,
		})
	}
	for i := range polls {
		polls[i].Options = byPoll[polls[i].ID]
	}
	return polls, nil
}

func (r Polls) Get(ctx context.Context, club kernel.ClubID, id string, viewer kernel.UserID) (domain.Poll, error) {
	row, err := sqlc.New(r.db).GetPoll(ctx, sqlc.GetPollParams{ID: id, ClubID: string(club)})
	if err != nil {
		return domain.Poll{}, or(err, domain.ErrPollNotFound)
	}
	polls, err := r.withOptions(ctx, []sqlc.ClubPoll{row}, viewer)
	if err != nil {
		return domain.Poll{}, err
	}
	return polls[0], nil
}

func (r Polls) List(ctx context.Context, club kernel.ClubID, viewer kernel.UserID) ([]domain.Poll, error) {
	rows, err := sqlc.New(r.db).ListPolls(ctx, string(club))
	if err != nil {
		return nil, err
	}
	return r.withOptions(ctx, rows, viewer)
}

func (r Polls) Create(ctx context.Context, poll domain.Poll) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.CreatePoll(ctx, sqlc.CreatePollParams{
			ID: poll.ID, ClubID: string(poll.Club), Question: poll.Question, CreatedByUserID: string(poll.CreatedBy),
			MultipleChoice: poll.Multiple, ClosesAt: sqlnull.Time(poll.ClosesAt),
		}); err != nil {
			return err
		}
		for _, option := range poll.Options {
			if err := queries.CreatePollOption(ctx, sqlc.CreatePollOptionParams{
				ID: option.ID, PollID: poll.ID, Label: option.Label, Position: int32(option.Position),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Polls) Vote(ctx context.Context, poll string, voter kernel.UserID, options []string) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if err := queries.DeleteVotes(ctx, sqlc.DeleteVotesParams{PollID: poll, UserID: string(voter)}); err != nil {
			return err
		}
		for _, option := range options {
			if err := queries.CreateVote(ctx, sqlc.CreateVoteParams{PollID: poll, OptionID: option, UserID: string(voter)}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r Polls) Close(ctx context.Context, club kernel.ClubID, id string) error {
	queries := sqlc.New(r.db)
	if _, err := queries.GetPoll(ctx, sqlc.GetPollParams{ID: id, ClubID: string(club)}); err != nil {
		return or(err, domain.ErrPollNotFound)
	}
	return queries.ClosePoll(ctx, sqlc.ClosePollParams{ID: id, ClubID: string(club)})
}

func (r Polls) Delete(ctx context.Context, club kernel.ClubID, id string) error {
	rows, err := sqlc.New(r.db).DeletePoll(ctx, sqlc.DeletePollParams{ID: id, ClubID: string(club)})
	return changed(rows, err, domain.ErrPollNotFound)
}
