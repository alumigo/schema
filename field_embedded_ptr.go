package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type EmbeddedPtr struct {
	parent  *Struct
	element Schema

	*FieldComposeField
	*FieldComposeIndex
	*FieldComposeName
}

func NewEmbeddedPtr(
	s *Struct,
	field reflect.StructField,
) []Field {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() != reflect.Pointer {
		return nil
	}

	node, ok := NewAuto(field.Type)
	if !ok {
		return nil
	}

	result := &EmbeddedPtr{
		FieldComposeField: NewFieldComposeField(field),
		FieldComposeIndex: NewFieldComposeIndex(field.Index[0]),
		FieldComposeName:  NewFieldComposeName(field),

		parent:  s,
		element: node,
	}

	return []Field{result}
}

func (this *EmbeddedPtr) ConcreteNode() Schema {

	return this
}

func (this *EmbeddedPtr) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.element.Traverse(fn)
}

func (this *EmbeddedPtr) Element() Schema {

	return this.element
}

func (this *EmbeddedPtr) Create() any {

	return this.element.Create()
}

func (this *EmbeddedPtr) New() reflect.Value {

	return this.element.New()
}

func (this *EmbeddedPtr) Type() reflect.Type {

	return this.field.Type
}

func (this *EmbeddedPtr) FieldModifiable() bool {

	return true
}

func (this *EmbeddedPtr) FieldModify(skips []reflect.Type, fn WithFieldParam) (Schema, error) {

	node, err := this.element.FieldModify(skips, fn)
	if err != nil {
		return nil, err
	}

	field := this.field
	field.Type = node.Type()
	field.PkgPath = ""

	return NewEmbeddedPtr(node.(*Pointer).Element().(*Struct), field)[0], nil
}

func (this *EmbeddedPtr) StructRef(c reflect.Value) any {

	return c.Field(this.index).Addr().Interface()
}

func (this *EmbeddedPtr) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(this.StructField(f))

}

func (this *EmbeddedPtr) StructField(f reflect.Value) reflect.Value {

	return f.Field(this.index)

}
