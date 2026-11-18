package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceInstanceCreation(t *testing.T) {

	{
		instance, ok := NewSlice(reflect.TypeOf([]Slice{}))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*[]Slice)
		assert.True(t, ok)

		_, ok = instance.Create().([]Slice)
		assert.True(t, ok)
	}
	{
		instance, ok := NewSlice(reflect.TypeOf([]Slice{}))
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return &[]Slice{} })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*[]Slice)
		assert.True(t, ok)

		_, ok = instance.Create().([]Slice)
		assert.True(t, ok)
	}
}
