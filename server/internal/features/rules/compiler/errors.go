package compiler

import (
	"fmt"

	"server/internal/core/apperr"
)

type TemplateError struct {
	Message string
}

func (e *TemplateError) Error() string {
	return e.Message
}

func (e *TemplateError) Unwrap() error {
	return apperr.ErrInvalidArgument
}

func NewTemplateError(message string) error {
	return &TemplateError{Message: message}
}

func templateErrorf(format string, args ...any) error {
	return &TemplateError{Message: fmt.Sprintf(format, args...)}
}
