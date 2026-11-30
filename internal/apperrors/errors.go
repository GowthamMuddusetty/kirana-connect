package apperrors

import "errors"

// ErrGroceryItemNotFound indicates that an item is missing or not owned by the requester.
var ErrGroceryItemNotFound = errors.New("grocery item not found")

// ErrUserNotFound indicates that a user does not exist.
var ErrUserNotFound = errors.New("user not found")

var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
