package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Map struct {
	composeType
	element Schema
	key     Schema
}

func NewMap(reflectType reflect.Type) (*Map, bool) {

	if reflectType.Kind() != reflect.Map {

		return nil, false
	}

	result := &Map{
		composeType: NewComposeType(reflectType),
	}

	var ok bool
	result.element, ok = NewAuto(reflectType.Elem())
	if !ok {
		return nil, false
	}
	result.key, ok = NewAuto(reflectType.Key())
	if !ok {
		return nil, false
	}

	return result, true
}

func (this *Map) Element() Schema {

	return this.element
}

func (this *Map) ConcreteNode() Schema {

	return this
}

func (this *Map) Key() Schema {

	return this.key
}

func (this *Map) Create() any {

	return reflect.MakeMap(this.composeType.Type()).Interface()
}

func (this *Map) New() reflect.Value {

	Type := this.composeType.Type()

	rv := reflect.New(Type)
	rv.Elem().Set(reflect.MakeMap(Type))
	return rv
}

func (this *Map) FieldModify(skips []reflect.Type, fn WithFieldParam) (result Schema) {

	result, _ = NewMap(reflect.MapOf(
		this.key.FieldModify(skips, fn).Type(),
		this.element.FieldModify(skips, fn).Type(),
	))

	return
}

//func (this *Map) OptionRecursive(visitor ...Option) (err error) {
//
//	err = this.Option(visitor...)
//	if err != nil {
//		return err
//	}
//	err = this.element.OptionRecursive(visitor...)
//	if err != nil {
//		return err
//	}
//	return this.key.OptionRecursive(visitor...)
//
//}

func (this *Map) Option(visitors ...Traverser) error {

	return Observers(visitors).Observe(this)
}

func (this *Map) Traverse(fn Traverser) error {

	err := fn(this)
	if err != nil {
		return err
	}

	err = this.element.Traverse(fn)
	if err != nil {
		return err
	}

	return this.key.Traverse(fn)
}

func (this *Map) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
