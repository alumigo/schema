package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type FieldDirect struct {
	parent  *Struct
	element Schema

	*FieldComposeField
	*FieldComposeIndex
	*FieldComposeName
}

func NewFieldDirect(
	s *Struct,
	field reflect.StructField,
) []Field {

	if field.Anonymous {
		return nil
	}

	node, ok := NewAuto(field.Type)
	if !ok {
		return nil
	}

	result := &FieldDirect{
		parent:            s,
		element:           node,
		FieldComposeField: NewFieldComposeField(field),
		FieldComposeIndex: NewFieldComposeIndex(field.Index[0]),
		FieldComposeName:  NewFieldComposeName(field),
	}

	return []Field{result}

}

func (this *FieldDirect) ConcreteNode() Schema {

	return this
}

//func (this *FieldDirect) Option(visitors ...Option) error {
//
//	return this.element.Option(visitors...)
//}
//
//func (this *FieldDirect) OptionRecursive(visitors ...Option) error {
//
//	err := this.Option(visitors...)
//	if err != nil {
//		return err
//	}
//	return this.element.OptionRecursive(visitors...)
//}

func (this *FieldDirect) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.element.Traverse(fn)
}

func (this *FieldDirect) Create() any {

	return this.element.Create()
}

func (this *FieldDirect) New() reflect.Value {

	return this.element.New()
}

func (this *FieldDirect) Element() Schema {

	return this.element
}

func (this *FieldDirect) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(this.StructField(f))

}

func (this *FieldDirect) StructField(f reflect.Value) reflect.Value {

	return f.Field(this.index)
}

func (this *FieldDirect) Type() reflect.Type {

	return this.field.Type
}

func (this *FieldDirect) StructRef(target reflect.Value) any {

	return this.StructField(target).Addr().Interface()

}

func (this *FieldDirect) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	node := this.element.FieldModify(skips, fn)

	field := this.field
	field.Type = node.Type()
	field = fn(field)

	self := *this
	self.element = node
	self.field = field
	return &self
}
