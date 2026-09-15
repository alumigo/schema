package schema

import "reflect"

type Factory func(reflect.Type) (Node, bool)

func ToFactory[N Node](f func(reflect.Type) (N, bool)) Factory {

	return func(t reflect.Type) (Node, bool) {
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
