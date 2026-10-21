package schema

import (
	"reflect"

	"github.com/alumigo/schema/addressable"
	//"github.com/alumigo/value/schema"
	"github.com/samber/lo"
)

type Primitive[T any] struct {
	composeType
}

func NewPrimitive(reflectType reflect.Type) (Schema, bool) {

	compose := NewComposeType(reflectType)

	switch reflectType.Kind() {
	case reflect.Bool:
		return &Primitive[bool]{composeType: compose}, true
	case reflect.Int:
		return &Primitive[int]{composeType: compose}, true
	case reflect.Int8:
		return &Primitive[int8]{composeType: compose}, true
	case reflect.Int16:
		return &Primitive[int16]{composeType: compose}, true
	case reflect.Int32:
		return &Primitive[int32]{composeType: compose}, true
	case reflect.Int64:
		return &Primitive[int64]{composeType: compose}, true
	case reflect.Uint:
		return &Primitive[uint]{composeType: compose}, true
	case reflect.Uint8:
		return &Primitive[uint8]{composeType: compose}, true
	case reflect.Uint16:
		return &Primitive[uint16]{composeType: compose}, true
	case reflect.Uint32:
		return &Primitive[uint32]{composeType: compose}, true
	case reflect.Uint64:
		return &Primitive[uint64]{composeType: compose}, true
	case reflect.Float32:
		return &Primitive[float32]{composeType: compose}, true
	case reflect.Float64:
		return &Primitive[float64]{composeType: compose}, true
	case reflect.String:
		return &Primitive[string]{composeType: compose}, true

	default:
		return nil, false
	}
}

func (this *Primitive[T]) Create() any {

	var v T
	return v
}

func (this *Primitive[T]) ConcreteNode() Schema {

	return this
}

func (this *Primitive[T]) OptionRecursive(visitors ...Option) error {

	return this.Option(visitors...)

}
func (this *Primitive[T]) Option(visitors ...Option) error {

	return Observers(visitors).Observe(this)
}

func (this *Primitive[T]) New() reflect.Value {

	return reflect.New(reflect.TypeFor[T]())
}

func (this *Primitive[T]) FieldModify(skips []reflect.Type, fn WithFieldParam) Schema {

	return this

}

//func (this *Primitive[T]) FieldAssignKey(fn AssignFieldParam) {
//
//}

func (this *Primitive[T]) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Primitive[T]) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}

//func (this *Primitive[T]) Schema() schema.Schema {
//
//	return schema.Schema{
//		Reflection: this.reflectType,
//	}
//}
