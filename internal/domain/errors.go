package domain

import (
	"fmt"
	"net/http"
)

type Error struct {
	Status  int               `json:"-"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"errors,omitempty"`
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) StatusCode() int {
	if e.Status == 0 {
		return http.StatusInternalServerError
	}
	return e.Status
}

func New(status int, message string) *Error {
	return &Error{Status: status, Message: message}
}

func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, message)
}

func NotFound(message string) *Error {
	return New(http.StatusNotFound, message)
}

func Validation(fields map[string]string) *Error {
	message := "Validation failed"
	if len(fields) == 1 {
		for field, detail := range fields {
			message = fmt.Sprintf("%s: %s", field, detail)
		}
	}
	return &Error{
		Status:  http.StatusUnprocessableEntity,
		Message: message,
		Fields:  fields,
	}
}
