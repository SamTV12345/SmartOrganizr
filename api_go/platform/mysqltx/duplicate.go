package mysqltx

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

func has(err error, number uint16) bool {
	problem, ok := errors.AsType[*mysql.MySQLError](err)
	return ok && problem.Number == number
}

// IsDuplicate says that a unique key refused a change.
func IsDuplicate(err error) bool { return has(err, 1062) }

// IsDeadlock says that a change was given up in favour of another and may be tried again.
func IsDeadlock(err error) bool { return has(err, 1213) }
