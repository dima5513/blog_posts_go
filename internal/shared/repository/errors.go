package repository

import (
	"errors"
	"fmt"
)

type ErrConstraintViolation struct {
	Constraint string
}

func (euv ErrConstraintViolation) Error() string {
	return fmt.Sprintf("constraint violation: %s", euv.Constraint)
}

var (
	ErrNotFoundEntity = errors.New("entity not found")
)
