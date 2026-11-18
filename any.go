package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/samber/lo"
)

var AnyType = func() reflect.Type {
	var v any
	return reflect.TypeOf(&v).Elem()
}()

type Any struct {
	composeType
	ComposeTraverseSelf

	newFactory func() any
}

func NewAny(reflectType reflect.Type) (*Any, bool) {

	if AnyType != reflectType {
		return nil, false
	}

	result := &Any{
		composeType: NewComposeType(reflectType),
	}
	result.ComposeTraverseSelf.Schema = result

	return result, true
}

func (this *Any) ConcreteNode() Schema {

	return this
}

func (this *Any) SetNewFactory(factory func() any) bool {

	rt := reflect.TypeOf(factory())

	if this.new().Type() == rt {

		this.newFactory = factory
		return true
	}

	if rt.Kind() == reflect.Pointer {

		this.newFactory = factory
		return true
	}

	return false

}

func (this *Any) Create() any {

	return this.New().Elem().Interface()
}

func (this *Any) New() reflect.Value {

	if this.newFactory != nil {

		return reflect.ValueOf(this.newFactory())
	}

	return this.new()
}

func (this *Any) new() reflect.Value {

	var v any
	return reflect.ValueOf(&v)
}

func (this *Any) FieldModify([]reflect.Type, WithFieldParam) Schema {

	return this

}

func (this *Any) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Any) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
