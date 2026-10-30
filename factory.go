package schema

import "reflect"

type Factory func(reflect.Type) (Schema, bool)

func ToFactory[N Schema](f func(reflect.Type) (N, bool)) Factory {

	return func(t reflect.Type) (Schema, bool) {
		return f(t)
	}
}

var Factories []Factory

func init() {

	Factories = []Factory{
		ToFactory(NewStruct),
		ToFactory(NewPrimitive),
		ToFactory(NewSlice),
		ToFactory(NewArray),
		ToFactory(NewMap),
		ToFactory(NewPointer),
		ToFactory(NewInterface),
		ToFactory(NewAny),
	}
}
