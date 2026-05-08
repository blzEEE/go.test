package errors

import "fmt"

// AppError кастомная ошибка приложения
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// NewAppError создает новую ошибку приложения
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Предопределенные ошибки
var (
	ErrNotFound     = NewAppError(404, "Resource not found", nil)
	ErrUnauthorized = NewAppError(401, "Unauthorized", nil)
	ErrForbidden    = NewAppError(403, "Forbidden", nil)
	ErrBadRequest   = NewAppError(400, "Bad request", nil)
	ErrInternal     = NewAppError(500, "Internal server error", nil)
)
