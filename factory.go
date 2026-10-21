package schema

import "reflect"

type Factory func(reflect.Type) (Schema, bool)

func ToFactory[N Schema](f func(reflect.Type) (N, bool)) Factory {

	return func(t reflect.Type) (Schema, bool) {
		return f(t)
	}
}

func Factories() []Factory {

	return []Factory{
		ToFactory(NewStruct),
		ToFactory(NewSlice),
		ToFactory(NewArray),
		ToFactory(NewPrimitive),
		ToFactory(NewMap),
		ToFactory(NewPointer),
		ToFactory(NewInterface),
		ToFactory(NewAny),
	}
}
