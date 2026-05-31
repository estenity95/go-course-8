package task08pointers

import "errors"

var ErrNilPointer = errors.New("nil pointer")

func ChangeValue(target *int, replacement int) error {
	if target == nil {
		return ErrNilPointer
	}

	*target = replacement
	return nil
}
