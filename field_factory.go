package schema

import "reflect"

type FieldFactory func(*Struct, reflect.StructField) []Field

func FieldFactories() []FieldFactory {

	return []FieldFactory{
		NewFieldDirect,

		NewEmbedded,
		NewEmbeddedField,

		NewEmbeddedPtr,
		NewEmbeddedPtrField,
	}
}
