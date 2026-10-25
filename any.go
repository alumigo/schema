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

var AnyTypeCompose = composeType{
	reflectType: AnyType,
}

type Any struct {
	composeType
	ComposeTraverseSelf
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

func (this *Any) Create() any {

	return nil
}
func (this *Any) New() reflect.Value {

	return reflect.Value{}
}

//func (this *Any) OptionRecursive(visitors ...Option) error {
//
//	return this.Option(visitors...)
//}
//
//func (this *Any) Option(visitors ...Option) error {
//
//	return Observers(visitors).Observe(this)
//}

//func (this *Any) Traverse(fn Option) error {
//
//	return fn(this)
//}

func (this *Any) FieldModify([]reflect.Type, WithFieldParam) Schema {

	return this

}

func (this *Any) FieldModifiedByAddress(fn []lo.Entry[reflect.Value, func(Field)]) {

}

func (this *Any) Address(f reflect.Value) (addressable.Addressable, error) {

	return addressable.NewPointerFromReflectValue(f)

}
