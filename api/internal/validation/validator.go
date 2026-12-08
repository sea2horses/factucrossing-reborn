package validation

import (
	"errors"
	"online-store-api/internal/logs"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/iancoleman/strcase"
)

type Validatable interface {
	Validate(*validator.Validate) error
}

/* gets set after SetupValidator */
var validate *validator.Validate = nil

func Validate[T Validatable](data T) error {
	return data.Validate(Validator())
}

func ValidateFields[T Validatable](data T) (*validator.ValidationErrors, error) {
	err := Validate(data)
	if err == nil {
		return nil, nil
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		return &validationErrors, nil
	}

	// Fallback for non-validation errors, such as InvalidValidationError.
	return nil, err
}

func Validator() *validator.Validate {
	if validate == nil {
		logs.Logger().Error("use of validator before setup")
		panic("cannot use nil validator, use SetupValidator() before calling")
	}
	return validate
}

func SetupValidator() error {
	var v *validator.Validate
	var ok bool

	if v, ok = binding.Validator.Engine().(*validator.Validate); !ok {
		logs.Logger().Error("gin validator engine mismatch, cannot setup validator")
		return errors.New("could not set up validator")
	}

	/* use json names instead! */
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, ok := strings.Cut(fld.Tag.Get("json"), ",")

		if !ok {
			name = strcase.ToSnake(name)
		}

		// skip if tag key says it should be ignored
		if name == "-" {
			return ""
		}
		return name
	})

	validate = v
	return nil
}
