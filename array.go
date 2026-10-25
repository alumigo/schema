package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Array struct {
	composeType
	element Schema
	size    int
}

func NewArray(reflectType reflect.Type) (*Array, bool) {

	if reflectType.Kind() != reflect.Array {
		return nil, false
	}

	item, ok := NewAuto(reflectType.Elem())
	if !ok {
		return nil, false
	}

	return &Array{
		composeType: NewComposeType(reflectType),
		element:     item,
		size:        reflectType.Len(),
	}, true
}

func (this *Array) Element() Schema {

	return this.element
}

func (this *Array) Create() any {

	return reflect.New(this.composeType.Type()).Elem().Interface()
}

func (this *Array) New() reflect.Value {

	return reflect.New(this.composeType.Type())
}

func (this *Array) FieldModify(skips []reflect.Type, fn WithFieldParam) (result Schema) {

	result, _ = NewArray(reflect.ArrayOf(
		this.size,
		this.element.FieldModify(skips, fn).Type(),
	))
	return
}

func (this *Array) ConcreteNode() Schema {

	return this
}

//func (this *Array) OptionRecursive(visitors ...Option) (err error) {
//
//	err = this.Option(visitors...)
//	if err != nil {
//		return
//	}
//
//	return this.element.OptionRecursive(visitors...)
//}

func (this *Array) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.element.Traverse(fn)
}

//func (this *Array) Option(visitors ...Option) (err error) {
//
//	return Observers(visitors).Observe(this)
//
//}

func (this *Array) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
