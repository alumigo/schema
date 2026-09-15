package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type ApplyOption interface {
	addressable.Addressable
	Apply(bind Node) error
}

type SchemaContainer interface {
	Schema() Node
}

type Node interface {
	Address(reflect.Value) (addressable.Addressable, error)

	Type() reflect.Type
	Create() any
	New() reflect.Value

	FieldModify([]reflect.Type, WithFieldParam) Node
	ConcreteNode() Node
	Option(...Option) error
	OptionRecursive(...Option) error
}

type Option = func(node Node) error

type AddressableOption interface {
	Identifier() string
	Apply(node Node) error
}
type WithFieldParam = func(reflect.StructField) reflect.StructField

type Field interface {
	ElementNode

	Index() int

	StructRef(reflect.Value) any
	Field() reflect.StructField
	StructField(reflect.Value) reflect.Value
	Names() []string
	SetNames(names []string)
}

type StructNode interface {
	Node
	Fields(onlyExported bool) []Field
	FieldLength() int
	Field(int) Field
}

type ElementNode interface {
	Node
	Element() Node
}

type MapNode interface {
	ElementNode
	Key() Node
}
