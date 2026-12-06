package internal

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Validatable interface {
	Validate(*validator.Validate) error
}

type FieldValidatable interface {
	Valdiate(*validator.Validate) validator.ValidationErrors
}

/* gets set after SetupValidator */
var validate *validator.Validate = nil

func Validator() *validator.Validate {
	if validate == nil {
		Logger().Error("use of validator before setup")
		panic("cannot use nil validator, use SetupValidator() before calling")
	}
	return validate
}

func SetupValidator() error {
	var v *validator.Validate
	var ok bool

	if v, ok = binding.Validator.Engine().(*validator.Validate); !ok {
		Logger().Error("gin validator engine mismatch, cannot setup validator")
	}

	/* use json names instead! */
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, ok := strings.Cut(fld.Tag.Get("json"), ",")

		if !ok {
			logger.Warn("field does not have a json tag, ignoring", "field", fld.Name)
		}

		// skip if tag key says it should be ignored
		if name == "-" || !ok {
			return ""
		}
		return name
	})

	validate = v
	return nil
}
