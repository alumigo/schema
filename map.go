package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
)

type Map struct {
	composeType

	element    Schema
	key        Schema
	newFactory func() any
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

func (this *Map) SetNewFactory(factory func() any) bool {

	rv := reflect.ValueOf(factory())

	if rv.Elem().Type() == this.Type() {

		if rv.IsNil() {
			return false
		}

		this.newFactory = factory
		return true
	}

	return false
}

func (this *Map) Create() any {

	return this.New().Elem().Interface()
}

func (this *Map) New() reflect.Value {

	if this.newFactory != nil {
		return reflect.ValueOf(this.newFactory())
	}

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

func (this *Map) Option(visitors ...Traverser) error {

	return Traversers(visitors).Traverse(this)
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
