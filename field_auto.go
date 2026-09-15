package schema

import (
	"slices"
)

func FieldAuto(
	Struct *Struct,
) (result []Field) {

	return FieldAutoFactory(Struct, FieldFactories())
}

func FieldAutoFactory(
	str *Struct,
	factories []FieldFactory,
) (result []Field) {

	numField := str.Type().NumField()

	for i := 0; i < numField; i++ {

		field := str.Type().Field(i)

		for _, f := range factories {

			fields := f(str, field)
			result = append(result, fields...)

		}

	}

	return slices.Clip(result)
}
