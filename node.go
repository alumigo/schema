package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type ApplyOption interface {
	addressable.Addressable
	Apply(bind Schema) error
}

type SchemaContainer interface {
	Schema() Schema
}

type Schema interface {
	Address(reflect.Value) (addressable.Addressable, error)

	Type() reflect.Type
	Create() any
	New() reflect.Value

	FieldModify([]reflect.Type, WithFieldParam) Schema
	ConcreteNode() Schema

	// Option option functions to the current Schema.
	// current implementation only for modifying struct field tag name
	Option(...Option) error
	// OptionRecursive apply Option recursively
	OptionRecursive(...Option) error
}

type Option = func(node Schema) error

type AddressableOption interface {
	Identifier() string
	Apply(node Schema) error
}
type WithFieldParam = func(reflect.StructField) reflect.StructField

type Field interface {
	ElementSchema

	Index() int

	StructRef(reflect.Value) any
	Field() reflect.StructField
	StructField(reflect.Value) reflect.Value
	Names() []string
	SetNames(names []string)
}

type StructSchema interface {
	Schema
	Fields(onlyExported bool) []Field
	FieldLength() int
	Field(int) Field
}

type ElementSchema interface {
	Schema
	Element() Schema
}

type MapSchema interface {
	ElementSchema
	Key() Schema
}
