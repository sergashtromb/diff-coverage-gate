package result

import "errors"

var (
	ErrInvalidArgs = errors.New("invalid args")
	ErrNoData      = errors.New("no data")
)
