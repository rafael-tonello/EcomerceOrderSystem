package apperrors

import "errors"

type Code string

const (
	CodeInvalidArgument Code = "invalid_argument"
	CodeNotFound        Code = "not_found"
	CodeConflict        Code = "conflict"
	CodeInternal        Code = "internal"
)

type Error struct {
	Code    Code
	Message string
	Err     error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func New(code Code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Err: err}
}

func InvalidArgument(message string, err error) *Error {
	return New(CodeInvalidArgument, message, err)
}

func NotFound(message string, err error) *Error {
	return New(CodeNotFound, message, err)
}

func Conflict(message string, err error) *Error {
	return New(CodeConflict, message, err)
}

func Internal(message string, err error) *Error {
	return New(CodeInternal, message, err)
}

func IsCode(err error, code Code) bool {
	var appErr *Error
	if !errors.As(err, &appErr) {
		return false
	}
	return appErr.Code == code
}
