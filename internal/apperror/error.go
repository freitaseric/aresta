package apperror

import "fmt"

type Kind string

const (
	KindValidation  Kind = "validation"
	KindConflict    Kind = "conflict"
	KindNotFound    Kind = "not_found"
	KindUnavailable Kind = "unavailable"
	KindInternal    Kind = "internal"
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Status  int
	Details any
	Cause   error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func (e *Error) String() string {
	if e.Cause == nil {
		return e.Message
	}

	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

func Validation(code, message string, details any) *Error {
	return &Error{
		Kind:    KindValidation,
		Code:    code,
		Message: message,
		Status:  422,
		Details: details,
	}
}

func Conflict(code, message string, details any) *Error {
	return &Error{
		Kind:    KindConflict,
		Code:    code,
		Message: message,
		Status:  409,
		Details: details,
	}
}

func Unavailable(code, message string, cause error) *Error {
	return &Error{
		Kind:    KindUnavailable,
		Code:    code,
		Message: message,
		Status:  503,
		Cause:   cause,
	}
}

func Internal(message string, cause error) *Error {
	return &Error{
		Kind:    KindInternal,
		Code:    "internal_error",
		Message: message,
		Status:  500,
		Cause:   cause,
	}
}

func Wrap(err error, message string) *Error {
	return &Error{
		Kind:    KindInternal,
		Code:    "internal_error",
		Message: message,
		Status:  500,
		Cause:   err,
	}
}

func New(code string, status int, message string) *Error {
	if code == "" {
		return nil
	}

	return &Error{
		Code:    code,
		Status:  status,
		Message: message,
	}
}
