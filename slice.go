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

	return &Slice{
		composeType: NewComposeType(reflectType),
		element:     item,
	}, true
}

func (this *Slice) Element() Schema {

	return this.element
}

func (this *Slice) Create() any {

	return reflect.MakeSlice(this.composeType.Type(), 0, 0).Interface()
}

func (this *Slice) New() reflect.Value {

	rv := reflect.New(this.composeType.Type())
	rv.Elem().Set(reflect.MakeSlice(this.composeType.Type(), 0, 0))
	return rv
}

func (this *Slice) FieldModify(skips []reflect.Type, fn WithFieldParam) (result Schema) {

	result, _ = NewSlice(reflect.SliceOf(this.element.FieldModify(skips, fn).Type()))
	return
}

func (this *Slice) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	return this.element.Traverse(fn)

}

//func (this *Slice) OptionRecursive(visitors ...Option) (err error) {
//
//	err = this.Option(visitors...)
//	if err != nil {
//		return
//	}
//
//	return this.element.OptionRecursive(visitors...)
//
//}

func (this *Slice) Option(visitors ...Traverser) error {

	return Observers(visitors).Observe(this)

}

func (this *Slice) ConcreteNode() Schema {

	return this
}

func (this *Slice) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
