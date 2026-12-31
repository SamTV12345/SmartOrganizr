// Package fault gives errors a kind, so that a rule in the domain does not need to know
// about HTTP and the HTTP adapter does not need to know every rule.
package fault

import "errors"

type Kind int

const (
	Internal      Kind = iota // a bug or an outage; the details are not for users
	Invalid                   // the request makes no sense
	Forbidden                 // not for this user
	NotFound                  // not there, or not for this user to know
	Conflict                  // not now, or too much of it
	TooLarge                  // more than is accepted
	Unsupported               // a kind of file that is not known
	Unprocessable             // the right kind of file, but not usable
	Unavailable               // this server cannot do it
	Unpaid                    // the account at another service has no budget
	Outside                   // another server did not do its part
)

// Error is a problem users may be told about.
type Error struct {
	Kind    Kind
	Message string
}

func New(kind Kind, message string) *Error { return &Error{Kind: kind, Message: message} }

func (e *Error) Error() string { return e.Message }

// KindOf returns Internal for everything that is not an Error.
func KindOf(err error) Kind {
	if known, ok := errors.AsType[*Error](err); ok {
		return known.Kind
	}
	return Internal
}
