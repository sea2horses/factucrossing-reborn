package models

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type APIError struct {
	Status      int               `json:"-"`
	Detail      string            `json:"detail"`
	FieldErrors map[string]string `json:"field_errors,omitempty"`
}

func (e *APIError) Error() string {
	if len(e.FieldErrors) == 0 {
		return e.Detail
	}
	return e.Detail + fmt.Sprintf(" + %d field error(s)", len(e.FieldErrors))
}

func (ae *APIError) FromValidationErrors(errs *validator.ValidationErrors, detail string) {
	uni := ut.New(en.New())
	translator, _ := uni.GetTranslator("en")
	ae.Detail = detail
	ae.FieldErrors = errs.Translate(translator)
}

/* Converts a generic error to a validation error */
func (ae *APIError) FromError(err error) {
	var a *APIError = &APIError{}
	if ok := errors.As(err, &a); ok {
		ae.Status = a.Status
		ae.Detail = a.Detail
		ae.FieldErrors = a.FieldErrors
		return
	}

	var v validator.ValidationErrors
	if ok := errors.As(err, &v); ok {
		ae.FromValidationErrors(&v, "one or more fields could not be validated")
		return
	}

	ae.Detail = err.Error()
	ae.FieldErrors = map[string]string{}
}

func NewError(status int, err error) *APIError {
	e := &APIError{
		Status: status,
	}
	e.FromError(err)
	return e
}

func BadRequest(err error) *APIError {
	return NewError(http.StatusBadRequest, err)
}

func Unauthorized(err error) *APIError {
	return NewError(http.StatusUnauthorized, err)
}

func Forbidden(err error) *APIError {
	return NewError(http.StatusForbidden, err)
}

func NotFound(err error) *APIError {
	return NewError(http.StatusNotFound, err)
}

func InternalServerError(err error) *APIError {
	return NewError(http.StatusInternalServerError, err)
}
