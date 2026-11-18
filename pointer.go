package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Pointer struct {
	composeType
	composeFactory

	element Schema
}

func NewPointer(reflectType reflect.Type) (*Pointer, bool) {

	if reflectType.Kind() != reflect.Pointer {

		return nil, false
	}

	element, ok := NewAuto(reflectType.Elem())
	if !ok {
		return nil, false
	}

	result := &Pointer{
		composeType: NewComposeType(reflectType),
		element:     element,
	}
	result.composeFactory.Schema = result

	return result, true

}

func (this *Pointer) Unwrap() any {

	return this.element
}

func (this *Pointer) Element() Schema {

	return this.element
}

func (this *Pointer) ConcreteNode() Schema {

	return this.element
}

//func (this *Pointer) Create() any {
//
//	return reflect.New(this.composeType.Type().Elem()).Interface()
//}
//
//func (this *Pointer) New() reflect.Value {
//
//	element := reflect.New(this.composeType.Type()).Elem()
//	element.Set(this.element.New())
//	return element
//}

func (this *Pointer) Create() any {

	return this.New().Elem().Interface()
}

func (this *Pointer) New() reflect.Value {

	rv, ok := this.composeFactory.New()
	if ok {
		return rv
	}

	rv = reflect.New(this.composeType.Type())
	rv.Elem().Set(this.element.New())
	return rv
}

func (this *Pointer) FieldModify(skips []reflect.Type, fn WithFieldParam) (result Schema) {

	result, _ = NewPointer(reflect.PointerTo(
		this.element.FieldModify(skips, fn).Type(),
	))

	return
}

func (this *Pointer) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.element.Traverse(fn)

}

func (this *Pointer) Option(visitors ...Traverser) error {

	return Traversers(visitors).Traverse(this)
}

func (this *Pointer) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
