package repository

import "errors"

// ErrUserUsernameConflict is returned by UserPersistence.Create when the insert
// violates the unique username constraint. Callers should use errors.Is
// instead of matching driver-specific strings.
var ErrUserUsernameConflict = errors.New("repository: username already taken")

// ErrUserUsernameInvalid is returned by UserPersistence.Create when the username
// has not been normalized before save. This enforces the invariant that all
// stored usernames are in their canonical form.
var ErrUserUsernameInvalid = errors.New("repository: username not normalized")
