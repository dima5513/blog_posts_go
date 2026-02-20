package validators

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

var dtoValidationMessages = map[string]string{
	"required":   "Field is required",
	"min":        "Minimum length is %s characters",
	"max":        "Maximum length is %s characters",
	"len":        "Length must be exactly %s characters",
	"email":      "Invalid email format",
	"url":        "Invalid URL format",
	"uuid":       "Invalid UUID format",
	"uuid4":      "Invalid UUID v4 format",
	"numeric":    "Field must contain only digits",
	"alpha":      "Field must contain only letters",
	"alphanum":   "Field must contain only letters and digits",
	"gte":        "Value must be greater than or equal to %s",
	"lte":        "Value must be less than or equal to %s",
	"gt":         "Value must be greater than %s",
	"lt":         "Value must be less than %s",
	"oneof":      "Allowed values: %s",
	"contains":   "Field must contain \"%s\"",
	"startswith": "Field must start with \"%s\"",
	"endswith":   "Field must end with \"%s\"",
	"ip":         "Invalid IP address format",
}

type ValidationError struct {
	Input   interface{} `json:"input"`
	Message string      `json:"message"`
}

func FormatValidationErrors(verrs validator.ValidationErrors) []ValidationError {

	errs := []ValidationError{}

	for _, fe := range verrs {

		ve := ValidationError{
			Input:   fe.Value(),
			Message: fe.Error(),
		}

		if msg, ok := dtoValidationMessages[fe.Tag()]; ok {

			if strings.Contains(msg, "%s") {
				ve.Message = fmt.Sprintf(msg, fe.Param())
			} else {
				ve.Message = msg
			}

		}

		errs = append(errs, ve)

	}

	return errs
}
