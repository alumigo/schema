package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	"github.com/alumigo/types"
	"github.com/samber/lo"
)

type Primitive[T any] struct {
	composeType
	ComposeTraverseSelf
}

func NewPrimitive(reflectType reflect.Type) (Schema, bool) {

	compose := NewComposeType(reflectType)

	switch reflectType.Kind() {
	case reflect.Bool:
		return newPrimitive[bool](compose), true
	case reflect.Int:
		return newPrimitive[int](compose), true
	case reflect.Int8:
		return newPrimitive[int8](compose), true
	case reflect.Int16:
		return newPrimitive[int16](compose), true
	case reflect.Int32:
		return newPrimitive[int32](compose), true
	case reflect.Int64:
		return newPrimitive[int64](compose), true
	case reflect.Uint:
		return newPrimitive[uint](compose), true
	case reflect.Uint8:
		return newPrimitive[uint8](compose), true
	case reflect.Uint16:
		return newPrimitive[uint16](compose), true
	case reflect.Uint32:
		return newPrimitive[uint32](compose), true
	case reflect.Uint64:
		return newPrimitive[uint64](compose), true
	case reflect.Float32:
		return newPrimitive[float32](compose), true
	case reflect.Float64:
		return newPrimitive[float64](compose), true
	case reflect.String:
		return newPrimitive[string](compose), true

	default:
		return nil, false
	}
}

func newPrimitive[T types.Primitive](compose ComposeType) Schema {

	result := &Primitive[T]{
		composeType: compose,
	}
	result.ComposeTraverseSelf.Schema = result
	return result
}

func (this *Primitive[T]) Create() any {

	var v T
	return v
}

func (this *Primitive[T]) ConcreteNode() Schema {

	return this
}

//func (this *Primitive[T]) OptionRecursive(visitors ...Option) error {
//
//	return this.Option(visitors...)
//
//}
//func (this *Primitive[T]) Option(visitors ...Option) error {
//
//	return Observers(visitors).Observe(this)
//}

func (this *Primitive[T]) New() reflect.Value {

	return reflect.New(reflect.TypeFor[T]())
}

func (this *Primitive[T]) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	return this

}

func (this *Primitive[T]) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Primitive[T]) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
