package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	//"github.com/alumigo/value/schema"
	"github.com/gookit/goutil/arrutil"
)

type EmbeddedPtrField struct {
	parent *Struct

	element Node
	field   Field

	*FieldComposeIndex
	//*FieldComposeField
}

func NewEmbeddedPtrField(
	s *Struct,
	field reflect.StructField,
) []Field {

	if !field.Anonymous {
		return nil
	}

	if field.Type.Kind() != reflect.Pointer {
		return nil
	}

	ptr, ok := NewPointer(field.Type)
	if !ok {
		return nil
	}

	str, ok := ptr.Element().(StructNode)
	if !ok {
		return nil
	}

	return arrutil.Map(str.Fields(true), func(item Field) (Field, bool) {

		//item := value.Value
		node, ok2 := NewAuto(item.Type())

		return &EmbeddedPtrField{
			FieldComposeIndex: NewFieldComposeIndex(field.Index[0]),
			//FieldComposeField: NewFieldComposeField(field),
			parent: s,
			field:  item,
			//index:   field.Index[0],
			element: node,
		}, ok2
	})

}

func (this *EmbeddedPtrField) Field() reflect.StructField {

	return this.field.Field()
}

func (this *EmbeddedPtrField) Names() []string {

	return this.field.Names()
}

func (this *EmbeddedPtrField) SetNames(names []string) {

	this.field.SetNames(names)
}

func (this *EmbeddedPtrField) ConcreteNode() Node {

	return this
}

func (this *EmbeddedPtrField) OptionRecursive(visitors ...Option) error {

	err := this.Option(visitors...)
	if err != nil {
		return err
	}
	return this.element.OptionRecursive(visitors...)

}

func (this *EmbeddedPtrField) Option(visitors ...Option) error {

	return Observers(visitors).Observe(this)
}

func (this *EmbeddedPtrField) Create() any {

	return this.element.Create()
}

func (this *EmbeddedPtrField) New() reflect.Value {

	return this.element.New()
}

func (this *EmbeddedPtrField) StructRef(target reflect.Value) any {

	return this.StructField(target).Addr().Interface()
}

func (this *EmbeddedPtrField) Type() reflect.Type {

	return this.field.Type()
}

func (this *EmbeddedPtrField) Element() Node {

	return this.element
}

func (this *EmbeddedPtrField) FieldModify(skips []reflect.Type, fn WithFieldParam) Node {

	self := *this
	self.field = this.field.FieldModify(skips, fn).(Field)
	return &self
}

func (this *EmbeddedPtrField) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(this.StructField(f))

}

func (this *EmbeddedPtrField) StructField(f reflect.Value) reflect.Value {

	mainStruct := f.Field(this.index)
	if mainStruct.IsNil() {

		buffer := reflect.New(mainStruct.Type().Elem())
		mainStruct.Set(buffer)

	}

	element := mainStruct.Elem()
	return this.field.StructField(element)
}
