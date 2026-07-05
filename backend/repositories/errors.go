package repositories

import "errors"

// Sentinel errors returned by repository implementations.
var (
	// ErrDuplicateEmail is returned when a user with the same email already exists.
	ErrDuplicateEmail = errors.New("email already registered")

	// ErrDuplicateImdb is returned when a user tries to add an IMDb item they already have in their list.
	ErrDuplicateImdb = errors.New("item already in list")

	// ErrNotFound is returned when a requested record does not exist.
	ErrNotFound = errors.New("record not found")

	// ErrForbidden is returned when a user attempts to access a resource they do not own.
	ErrForbidden = errors.New("forbidden")
)
