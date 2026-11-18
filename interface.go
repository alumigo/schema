package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/samber/lo"
)

type Interface struct {
	composeType
	ComposeTraverseSelf

	newFactory func() any
}

func NewInterface(reflectType reflect.Type) (*Interface, bool) {

	if reflectType.Kind() != reflect.Interface {
		return nil, false
	}

	if reflectType.String() == "interface {}" {
		return nil, false
	}

	result := &Interface{
		composeType: NewComposeType(reflectType),
	}
	result.ComposeTraverseSelf.Schema = result
	return result, true

}

func (this *Interface) SetNewFactory(factory func() any) bool {

	rv := reflect.ValueOf(factory())

	if rv.Elem().Type().Implements(this.Type()) {

		this.newFactory = factory
		return true
	}

	return false
}

func (this *Interface) Create() any {

	return this.New().Elem().Interface()

}

func (this *Interface) New() reflect.Value {

	if this.newFactory != nil {

		rv := reflect.New(this.composeType.Type())
		rv.Elem().Set(reflect.ValueOf(this.newFactory()).Elem())

		return rv
	}

	return reflect.New(this.composeType.Type())
}

func (this *Interface) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	return this

}

func (this *Interface) ConcreteNode() Schema {

	return this
}

func (this *Interface) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Interface) Implement(value reflect.Type) bool {

	return value.Implements(this.reflectType)

}

func (this *Interface) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
