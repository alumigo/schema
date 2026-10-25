package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/gookit/goutil/arrutil"
)

type EmbeddedField struct {
	parent  *Struct
	field   Field
	element Schema
	*FieldComposeIndex
}

func NewEmbeddedField(
	s *Struct,
	field reflect.StructField,
) []Field {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() == reflect.Pointer {
		return nil
	}

	fields, ok := NewStruct(field.Type)
	if !ok {
		return nil
	}

	return arrutil.Map(fields.Fields(true), func(item Field) (Field, bool) {

		node, ok2 := NewAuto(item.Type())

		return &EmbeddedField{
			FieldComposeIndex: NewFieldComposeIndex(field.Index[0]),

			parent:  s,
			field:   item,
			element: node,
		}, ok2
	})

}

func (this *EmbeddedField) Field() reflect.StructField {

	return this.field.Field()
}

func (this *EmbeddedField) Names() []string {

	return this.field.Names()
}

func (this *EmbeddedField) SetNames(names []string) {

	//f := this.field.Field().Name
	//_ = f

	this.field.SetNames(names)
}

func (this *EmbeddedField) ConcreteNode() Schema {

	return this
}

func (this *EmbeddedField) Create() any {

	return this.element.Create()
}

func (this *EmbeddedField) New() reflect.Value {

	return this.element.New()
}

func (this *EmbeddedField) Element() Schema {

	return this.element
}

func (this *EmbeddedField) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedField) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	self := *this
	self.field = this.field.FieldModify(skips, fn).(Field)
	return &self
}

//func (this *EmbeddedField) OptionRecursive(visitor ...Option) error {
//
//	err := this.Option(visitor...)
//	if err != nil {
//		return err
//	}
//	return this.element.OptionRecursive(visitor...)
//
//}

func (this *EmbeddedField) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}
	return this.element.Traverse(fn)
}

//func (this *EmbeddedField) Option(visitors ...Option) error {
//
//	return Observers(visitors).Observe(this)
//}

func (this *EmbeddedField) StructRef(c reflect.Value) any {

	return this.StructField(c).Addr().Interface()

}

func (this *EmbeddedField) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(this.StructField(f))

}

func (this *EmbeddedField) StructField(f reflect.Value) reflect.Value {

	field := f.Field(this.index)
	return this.field.StructField(field)

}
