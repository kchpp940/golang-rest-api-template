package repository

import "errors"

// ErrUserUsernameConflict is returned by UserPersistence.Create when the insert
// violates the unique username constraint. Callers should use errors.Is
// instead of matching driver-specific strings.
var ErrUserUsernameConflict = errors.New("repository: username already taken")

// ErrBookAlreadyDeleted is returned when an operation targets a book that has
// already been soft-deleted. Callers should use errors.Is to distinguish this
// case from a genuinely missing record (gorm.ErrRecordNotFound).
var ErrBookAlreadyDeleted = errors.New("repository: book already deleted")
