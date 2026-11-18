package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/samber/lo"
)

type Primitive struct {
	composeType
	composeFactory

	ComposeTraverseSelf
}

func NewPrimitive(reflectType reflect.Type) (Schema, bool) {

	compose := NewComposeType(reflectType)

	switch reflectType.Kind() {
	case reflect.Bool,
		reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64,
		reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64,
		reflect.Float32,
		reflect.Float64,
		reflect.String:
		result := &Primitive{
			composeType: compose,
		}
		result.ComposeTraverseSelf.Schema = result
		result.composeFactory.Schema = result

		return result, true

	default:
		return nil, false
	}
}

func (this *Primitive) ConcreteNode() Schema {

	return this
}

func (this *Primitive) Create() any {

	return this.New().Elem().Interface()
}

func (this *Primitive) New() reflect.Value {

	rv, ok := this.composeFactory.New()
	if ok {
		return rv
	}

	return reflect.New(this.reflectType)
}

func (this *Primitive) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	return this

}

func (this *Primitive) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Primitive) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
