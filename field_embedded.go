package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Embedded struct {
	parent  *Struct
	element Schema
	*FieldComposeIndex
	*FieldComposeName
	*FieldComposeField
}

func NewEmbedded(
	s *Struct,
	field reflect.StructField,
) []Field {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() == reflect.Pointer {
		return nil
	}

	node, ok := NewAuto(field.Type)
	if !ok {
		return nil
	}

	result := &Embedded{
		FieldComposeIndex: NewFieldComposeIndex(field.Index[0]),
		FieldComposeField: NewFieldComposeField(field),
		FieldComposeName:  NewFieldComposeName(field),
		parent:            s,
		element:           node,
	}

	return []Field{result}
}

func (this *Embedded) ConcreteNode() Schema {

	return this
}

//func (this *Embedded) OptionRecursive(visitor ...Option) error {
//
//	err := this.Option(visitor...)
//	if err != nil {
//		return err
//	}
//	return this.element.OptionRecursive(visitor...)
//
//}

func (this *Embedded) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.element.Traverse(fn)
}

//func (this *Embedded) Option(visitors ...Option) error {
//
//	return Observers(visitors).Observe(this)
//}

func (this *Embedded) Element() Schema {

	return this.element
}

func (this *Embedded) Create() any {

	return this.element.Create()
}

func (this *Embedded) New() reflect.Value {

	return this.element.New()
}

func (this *Embedded) Type() reflect.Type {

	return this.field.Type
}

func (this *Embedded) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(this.StructField(f))

}

func (this *Embedded) StructField(f reflect.Value) reflect.Value {

	return f.Field(this.index)
}

func (this *Embedded) StructRef(target reflect.Value) any {

	return target.Field(this.index).Addr().Interface()
}

func (this *Embedded) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	node := this.element.FieldModify(skips, fn)

	field := this.field
	field.Type = node.Type()
	field = fn(field)

	self := *this
	self.element = node
	self.field = field
	return &self
}
