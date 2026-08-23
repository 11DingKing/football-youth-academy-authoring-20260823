package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrInvalidState = errors.New("invalid state")
	ErrForbidden    = errors.New("forbidden")
	ErrCapacity     = errors.New("capacity exceeded")
	ErrCancelled    = errors.New("cancelled")
)
