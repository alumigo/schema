package addressable

type StdValue[P any, T any] struct {
	value T
	Addressable
}

func NewValue[P any, T any](ptr *P, value T) *StdValue[P, T] {

	add := NewPointer(ptr)

	return &StdValue[P, T]{
		value:       value,
		Addressable: add,
	}
}

func (v *StdValue[P, T]) Value() any {

	return v.value
}

func (v *StdValue[P, T]) ValueT() T {

	return v.value
}
