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

	result := &Array{
		composeType: NewComposeType(reflectType),
		element:     item,
		size:        reflectType.Len(),
	}

	return result, true

}

func (this *Array) Element() Schema {

	return this.element
}

func (this *Array) Create() any {

	return this.New().Elem().Interface()
}

func (this *Array) New() reflect.Value {

	return reflect.New(this.composeType.Type())
}

func (this *Array) FieldModify(skips []reflect.Type, fn WithFieldParam) (Schema, error) {

	element, err := this.element.FieldModify(skips, fn)
	if err != nil {
		return nil, err
	}

	result, _ := NewArray(reflect.ArrayOf(
		this.size,
		element.Type(),
	))

	return result, nil
}

func (this *Array) ConcreteNode() Schema {

	return this
}

func (this *Array) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.element.Traverse(fn)
}

func (this *Array) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
