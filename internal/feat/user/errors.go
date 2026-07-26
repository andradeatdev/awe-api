package user

import (
	"net/http"

	"awe-api/pkg/httpx"
)

var ErrUserNotFound = httpx.AppError{
	Code:    "USER_NOT_FOUND",
	Message: "User not found",
	Status:  http.StatusNotFound,
}

var ErrEmailAlreadyExists = httpx.AppError{
	Code:    "EMAIL_ALREADY_EXISTS",
	Message: "Email already exists",
	Status:  http.StatusConflict,
}

var ErrNicknameAlreadyExists = httpx.AppError{
	Code:    "NICKNAME_ALREADY_EXISTS",
	Message: "Nickname already taken",
	Status:  http.StatusConflict,
}

var ErrInvalidCredentials = httpx.AppError{
	Code:    "INVALID_CREDENTIALS",
	Message: "Invalid email or password",
	Status:  http.StatusUnauthorized,
}

var ErrValidation = httpx.AppError{
	Code:    "VALIDATION_ERROR",
	Message: "Invalid request",
	Status:  http.StatusUnprocessableEntity,
}
