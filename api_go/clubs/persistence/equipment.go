package persistence

import (
	"context"
	"database/sql"
	"time"

	"api_go/clubs/domain"
	"api_go/clubs/persistence/sqlc"
	"api_go/kernel"
	"api_go/platform/mysqltx"
	"api_go/platform/sqlnull"
)

type Equipment struct{ db *sql.DB }

var _ domain.Equipment = Equipment{}

func NewEquipment(db *sql.DB) Equipment { return Equipment{db} }

func toItem(row sqlc.ClubEquipment) domain.Item {
	return domain.Item{
		ID: row.ID, Club: kernel.ClubID(row.ClubID), Kind: row.Kind, Name: row.Name, Manufacturer: row.Manufacturer.String,
		SerialNumber: row.SerialNumber.String, InventoryNumber: row.InventoryNumber.String, Size: row.Size.String,
		ConditionNote: row.ConditionNote.String, NextMaintenance: sqlnull.TimePtr(row.NextMaintenance), Retired: row.Retired,
	}
}

func toLoan(row sqlc.ClubEquipmentLoan) domain.Loan {
	return domain.Loan{
		ID: row.ID, Item: row.EquipmentID, User: kernel.UserID(row.UserID.String), Borrower: row.BorrowerName,
		LentOn: row.LentOn, DueOn: sqlnull.TimePtr(row.DueOn), ReturnedOn: sqlnull.TimePtr(row.ReturnedOn), Note: row.Note.String,
	}
}

func withOpenLoan(row sqlc.GetItemRow) domain.Item {
	item := toItem(row.ClubEquipment)
	if row.LoanID.Valid {
		item.Loan = &domain.Loan{
			ID: row.LoanID.String, Item: item.ID, User: kernel.UserID(row.UserID.String), Borrower: row.BorrowerName.String,
			LentOn: row.LentOn.Time, DueOn: sqlnull.TimePtr(row.DueOn), Note: row.LoanNote.String,
		}
	}
	return item
}

func (r Equipment) Get(ctx context.Context, club kernel.ClubID, id string) (domain.Item, error) {
	row, err := sqlc.New(r.db).GetItem(ctx, sqlc.GetItemParams{ID: id, ClubID: string(club)})
	return withOpenLoan(row), or(err, domain.ErrItemNotFound)
}

func (r Equipment) List(ctx context.Context, club kernel.ClubID) ([]domain.Item, error) {
	rows, err := sqlc.New(r.db).ListItems(ctx, string(club))
	items := make([]domain.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, withOpenLoan(sqlc.GetItemRow(row)))
	}
	return items, err
}

func uniqueNumber(err error) error {
	if mysqltx.IsDuplicate(err) {
		return domain.ErrNumberTaken
	}
	return err
}

func (r Equipment) Create(ctx context.Context, item domain.Item) error {
	return uniqueNumber(sqlc.New(r.db).CreateItem(ctx, sqlc.CreateItemParams{
		ID: item.ID, ClubID: string(item.Club), Kind: item.Kind, Name: item.Name, Manufacturer: sqlnull.Text(item.Manufacturer),
		SerialNumber: sqlnull.Text(item.SerialNumber), InventoryNumber: sqlnull.Text(item.InventoryNumber), Size: sqlnull.Text(item.Size),
		ConditionNote: sqlnull.Text(item.ConditionNote), NextMaintenance: sqlnull.Time(item.NextMaintenance), Retired: item.Retired,
	}))
}

func (r Equipment) Change(ctx context.Context, item domain.Item) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		if _, err := queries.LockItem(ctx, sqlc.LockItemParams{ID: item.ID, ClubID: string(item.Club)}); err != nil {
			return or(err, domain.ErrItemNotFound)
		}
		if item.Retired {
			if err := notOnLoan(ctx, queries, item.ID); err != nil {
				return err
			}
		}
		return uniqueNumber(queries.UpdateItem(ctx, sqlc.UpdateItemParams{
			ID: item.ID, ClubID: string(item.Club), Kind: item.Kind, Name: item.Name, Manufacturer: sqlnull.Text(item.Manufacturer),
			SerialNumber: sqlnull.Text(item.SerialNumber), InventoryNumber: sqlnull.Text(item.InventoryNumber), Size: sqlnull.Text(item.Size),
			ConditionNote: sqlnull.Text(item.ConditionNote), NextMaintenance: sqlnull.Time(item.NextMaintenance), Retired: item.Retired,
		}))
	})
}

func notOnLoan(ctx context.Context, queries *sqlc.Queries, item string) error {
	open, err := queries.CountOpenLoans(ctx, item)
	if err == nil && open > 0 {
		return domain.ErrOnLoan
	}
	return err
}

func (r Equipment) Lend(ctx context.Context, club kernel.ClubID, loan domain.Loan) error {
	return mysqltx.Run(ctx, r.db, func(tx *sql.Tx) error {
		queries := sqlc.New(tx)
		retired, err := queries.LockItem(ctx, sqlc.LockItemParams{ID: loan.Item, ClubID: string(club)})
		if err != nil {
			return or(err, domain.ErrItemNotFound)
		}
		if retired {
			return domain.ErrRetired
		}
		if err := notOnLoan(ctx, queries, loan.Item); err != nil {
			return err
		}
		return queries.CreateLoan(ctx, sqlc.CreateLoanParams{
			ID: loan.ID, EquipmentID: loan.Item, UserID: sqlnull.Text(loan.User), BorrowerName: loan.Borrower,
			LentOn: loan.LentOn, DueOn: sqlnull.Time(loan.DueOn), Note: sqlnull.Text(loan.Note),
		})
	})
}

func (r Equipment) Loan(ctx context.Context, club kernel.ClubID, item, id string) (domain.Loan, error) {
	row, err := sqlc.New(r.db).GetLoan(ctx, sqlc.GetLoanParams{ID: id, EquipmentID: item, ClubID: string(club)})
	return toLoan(row), or(err, domain.ErrLoanNotFound)
}

func (r Equipment) Loans(ctx context.Context, club kernel.ClubID, item string) ([]domain.Loan, error) {
	rows, err := sqlc.New(r.db).ListLoans(ctx, sqlc.ListLoansParams{EquipmentID: item, ClubID: string(club)})
	loans := make([]domain.Loan, 0, len(rows))
	for _, row := range rows {
		loans = append(loans, toLoan(row))
	}
	return loans, err
}

func (r Equipment) Return(ctx context.Context, id string, day time.Time) error {
	rows, err := sqlc.New(r.db).ReturnLoan(ctx, sqlc.ReturnLoanParams{ID: id, ReturnedOn: sqlnull.Time(&day)})
	return changed(rows, err, domain.ErrAlreadyReturned)
}

func (r Equipment) Borrowed(ctx context.Context, club kernel.ClubID, user kernel.UserID) ([]domain.Item, error) {
	rows, err := sqlc.New(r.db).ListBorrowed(ctx, sqlc.ListBorrowedParams{ClubID: string(club), UserID: sqlnull.Text(user)})
	items := make([]domain.Item, 0, len(rows))
	for _, row := range rows {
		item, loan := toItem(row.ClubEquipment), toLoan(row.ClubEquipmentLoan)
		item.Loan = &loan
		items = append(items, item)
	}
	return items, err
}
