package validators

import (
	"reflect"

	"github.com/dima5513/posts-blog/internal/shared/types"
	"github.com/go-playground/validator/v10"
)

type DtoValidator struct {
	validator *validator.Validate
}

func NewDtoValidator() *DtoValidator {

	v := validator.New()

	RegisterOptionalType[string](v)
	RegisterOptionalType[bool](v)
	RegisterOptionalType[int](v)

	return &DtoValidator{validator: v}
}

func (dv *DtoValidator) Validate(i any) error {
	if err := dv.validator.Struct(i); err != nil {
		return err
	}
	return nil
}

func RegisterOptionalType[T any](validator *validator.Validate) {
	validator.RegisterCustomTypeFunc(func(field reflect.Value) interface{} {
		if opt, ok := field.Interface().(types.Optional[T]); ok {
			if opt.Set {
				return opt.Value
			}
			return nil
		}
		return nil
	}, types.Optional[T]{})
}
