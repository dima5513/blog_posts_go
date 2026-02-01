package validators

import (
	"github.com/go-playground/validator/v10"
)

type DtoValidator struct {
	validator *validator.Validate
}

func NewDtoValidator() *DtoValidator {
	return &DtoValidator{validator: validator.New()}
}

func (dv *DtoValidator) Validate(i any) error {
	if err := dv.validator.Struct(i); err != nil {
		return err
	}
	return nil
}
