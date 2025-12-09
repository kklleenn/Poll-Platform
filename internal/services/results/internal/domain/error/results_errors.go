package error

import "errors"

var (
	ErrPollNotFound    = errors.New("poll not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrNoVotes         = errors.New("no votes found")
	ErrDatabaseError   = errors.New("database error")
	ErrInternalError   = errors.New("internal server error")
)
