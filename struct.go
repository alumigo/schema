package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/samber/lo"
)

type Struct struct {
	composeType
	composeFactory

	fields []Field
}

func NewStruct(reflectType reflect.Type) (*Struct, bool) {

	if reflectType.Kind() != reflect.Struct {

		return nil, false
	}

	result := &Struct{
		composeType: NewComposeType(reflectType),
	}
	result.composeFactory.Schema = result

	result.fields = FieldAuto(result)

	return result, true
}

func (this *Struct) Fields(onlyExported bool) []Field {

	fields := this.fields

	if onlyExported {
		fields = lo.Filter(fields, func(item Field, index int) bool {
			return item.Field().IsExported()
		})
	}

	return fields
}

func (this *Struct) FieldLength() int {

	return len(this.fields)
}

func (this *Struct) ConcreteNode() Schema {

	return this
}

func (this *Struct) Field(index int) Field {

	return this.fields[index]
}

func (this *Struct) Create() any {

	return this.New().Elem().Interface()
}

//func (this *Struct) SetNewFactory(factory func() any) bool {
//
//	result := factory()
//
//	if reflect.TypeOf(result) == this.New().Type() {
//
//		this.newFactory = factory
//		return true
//	}
//
//	return false
//}

func (this *Struct) New() reflect.Value {

	result, ok := this.composeFactory.New()
	if ok {
		return result
	}

	return reflect.New(this.composeType.Type())
}

func (this *Struct) Option(visitors ...Traverser) error {

	return Traversers(visitors).Traverse(this)

}

func (this *Struct) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	for _, field := range this.fields {

		err = field.Traverse(fn)
		if err != nil {
			return err
		}
	}

	return nil

}

func (this *Struct) FieldModify(skips []reflect.Type, fn WithFieldParam) (result Schema) {

	for _, skip := range skips {
		if this.Type() == skip {
			return this
		}
	}

	fields := make([]reflect.StructField, 0, len(this.fields))
	for _, field := range this.fields {

		fields = append(fields, field.FieldModify(skips, fn).(Field).Field())
	}

	result, _ = NewStruct(reflect.StructOf(fields))
	return
}

func (this *Struct) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
