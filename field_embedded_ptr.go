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

//func (this *EmbeddedPtr) OptionRecursive(visitors ...Option) error {
//
//	err := this.Option(visitors...)
//	if err != nil {
//		return err
//	}
//	return this.element.OptionRecursive(visitors...)
//
//}
//
//func (this *EmbeddedPtr) Option(visitors ...Option) error {
//
//	return Observers(visitors).Observe(this)
//}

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

func (this *EmbeddedPtr) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	node := this.element.FieldModify(skips, fn)

	field := this.field
	field.Type = node.Type()
	field = fn(field)

	self := *this
	self.element = node
	self.field = field
	return &self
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
