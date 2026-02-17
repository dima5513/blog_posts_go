package types

import "encoding/json"

type Optional[T any] struct {
	Value *T
	Set   bool
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true

	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = &value
	return nil
}

func (o *Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Set {
		return nil, nil
	}

	if o.Value == nil {
		return []byte("null"), nil
	}

	return json.Marshal(*o.Value)
}
