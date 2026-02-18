package domain

import "errors"

var (
	ErrFlagNotFound     = errors.New("flag not found")
	ErrFlagAlreadyExists = errors.New("flag already exists")
	ErrEmptyKey         = errors.New("flag key must not be empty")
	ErrInvalidKeyFormat = errors.New("flag key must be alphanumeric, dashes, or underscores")
)
