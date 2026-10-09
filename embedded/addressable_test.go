package embedded

import (
	"testing"

	"github.com/alumigo/schema"
	"github.com/alumigo/schema/addressable"
	"github.com/gookit/goutil/reflects"
	"github.com/stretchr/testify/assert"
)

type TestValidatorStruct struct {
	Primitive string         `json:"primitive"`
	Slice     []int          `json:"slice"`
	Map       map[int]string `json:"map"`
}

func (this *TestValidatorStruct) EmbeddedOption() []addressable.Value {

	return []addressable.Value{

		addressable.NewValue(this, "Struct value"),

		addressable.NewValue(&this.Primitive, "Primitive value"),

		//NewOption(&this.Slice, Validator[[]int](
		//	validator.NewSliceItem[int](validator.NewMinimum(0, true)),
		//	validator.NewSliceLength[int](validator.NewMaximum(5, true)),
		//)),
		//
		//NewOption(&this.Map, Validator[[]int](
		//	validator.NewSliceItem[int](validator.NewMinimum(0, true)),
		//	validator.NewSliceLength[int](validator.NewMaximum(5, true)),
		//)),
	}
}

func NodeAddressableTestValidatorStruct(data any) ([]addressable.Value, bool) {

	target, ok := data.(*TestValidatorStruct)

	if !ok {
		return nil, false
	}

	return target.EmbeddedOption(), true
}

//
//func NodeAddressable[T addressable.Addressable](
//	n schema.Node,
//	addrFactories func(any) ([]T, bool),
//) ([]T, error) {
//
//	var ok bool
//	var options []T
//	value := n.New()
//	options, ok = addrFactories(value.Interface())
//	if !ok {
//		options, ok = addrFactories(value.Elem().Interface())
//		if !ok {
//			return nil, nil
//		}
//	}
//
//	addressable, ok := n.Address(value.Elem())
//	if !ok {
//		return nil, nil
//	}
//
//	var results []T
//	for _, option := range options {
//		if option.Identifier() == addressable.Identifier() {
//			results = append(results, option)
//		}
//	}
//
//	return results, nil
//}

func TestAddressableField(t *testing.T) {

	var data TestValidatorStruct
	n, ok := schema.NewAuto(reflects.TypeOf(&data).Elem())
	if !ok {
		assert.True(t, ok)
	}

	result := map[string]any{}

	err := n.OptionRecursive(ResolverStructField(NodeAddressableTestValidatorStruct, func(n schema.Node, a addressable.Value) error {

		field, ok := n.(schema.Field)
		if !ok {
			return nil
		}

		for _, f := range field.Names() {

			result[f] = a.Value()
		}
		return nil
	}))

	assert.NoError(t, err)
	assert.Equal(t, result, map[string]any{
		"Primitive": "Primitive value",
	})

}

func TestAddressableType(t *testing.T) {

	var data TestValidatorStruct
	n, ok := schema.NewAuto(reflects.TypeOf(&data).Elem())
	if !ok {
		assert.True(t, ok)
	}

	var result any

	err := n.OptionRecursive(ResolverType(NodeAddressableTestValidatorStruct, func(n schema.Node, a addressable.Value) error {

		result = a.Value()
		return nil
	}))

	assert.NoError(t, err)
	assert.Equal(t, result, "Struct value")

}
