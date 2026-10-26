package apperrors

import "errors"

// ErrGroceryItemNotFound indicates that an item is missing or not owned by the requester.
var ErrGroceryItemNotFound = errors.New("grocery item not found")
