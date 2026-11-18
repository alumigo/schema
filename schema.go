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

	// SetNewFactory
	// set function to create new instance of value
	// must pointer to schema value type
	// this affect Create and New result
	SetNewFactory(func() any) bool

	Type() reflect.Type

	// Create
	// create a concrete of value
	Create() any

	// New
	// create reflection of pointer to value
	New() reflect.Value

	FieldModify([]reflect.Type, WithFieldParam) Schema
	ConcreteNode() Schema

	// Traverse option functions to the current Schema.
	// current implementation only for modifying struct field tag name
	Traverse(Traverser) error
}

type Traverser = func(Schema) error

type AddressableOption interface {
	Identifier() string
	Apply(Schema) error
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
