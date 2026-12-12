package apperrors

import "errors"

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrAccountInactive     = errors.New("your account is inactive")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")

	// ErrUserNotFound indicates that a user does not exist.
	ErrUserNotFound = errors.New("user not found")

	// ErrGroceryItemNotFound indicates that an item is missing or not owned by the requester.
	ErrGroceryItemNotFound = errors.New("grocery item not found")

	// ErrEmailAlreadyExists indicates that the email is already registered.
	ErrEmailAlreadyExists = errors.New("email already exists")

	// ErrPhoneAlreadyExists indicates that the phone number is already registered.
	ErrPhoneAlreadyExists = errors.New("phone number already exists")
)
