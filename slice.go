package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Slice struct {
	composeType

	element Schema
}

func NewSlice(
	reflectType reflect.Type,
) (*Slice, bool) {

	if reflectType.Kind() != reflect.Slice {

		return nil, false
	}

	item, ok := NewAuto(reflectType.Elem())
	if !ok {
		return nil, false
	}

	result := &Slice{
		composeType: NewComposeType(reflectType),
		element:     item,
	}

	return result, true

}

func (this *Slice) Element() Schema {

	return this.element
}

func (this *Slice) Create() any {

	return this.New().Elem().Interface()
}

func (this *Slice) New() reflect.Value {

	rv := reflect.New(this.composeType.Type())
	rv.Elem().Set(reflect.MakeSlice(this.composeType.Type(), 0, 0))
	return rv
}

func (this *Slice) FieldModify(skips []reflect.Type, fn WithFieldParam) (Schema, error) {

	element, err := this.element.FieldModify(skips, fn)
	if err != nil {
		return nil, err
	}

	result, _ := NewSlice(reflect.SliceOf(element.Type()))
	return result, nil
}

func (this *Slice) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.element.Traverse(fn)

}

func (this *Slice) Option(visitors ...Traverser) error {

	return Traversers(visitors).Traverse(this)

}

func (this *Slice) ConcreteNode() Schema {

	return this
}

func (this *Slice) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
