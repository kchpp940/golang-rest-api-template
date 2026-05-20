package repository

import "errors"

// ErrUserUsernameConflict is returned by UserPersistence.Create when the insert
// violates the unique username constraint. Callers should use errors.Is
// instead of matching driver-specific strings.
var ErrUserUsernameConflict = errors.New("repository: username already taken")

// ErrBookNotOwned is returned when a book operation fails because the actor
// is not the book's owner. Callers should use errors.Is to check for this
// sentinel error rather than comparing strings.
var ErrBookNotOwned = errors.New("repository: book not owned by actor")
