package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPrimitiveInstanceCreation(t *testing.T) {

	{
		instance, ok := NewPrimitive(reflect.TypeOf(""))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*string)
		assert.True(t, ok)

		_, ok = instance.Create().(string)
		assert.True(t, ok)
	}
	{
		instance, ok := NewPrimitive(reflect.TypeOf(""))
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return new("abc") })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*string)
		assert.True(t, ok)

		_, ok = instance.Create().(string)
		assert.True(t, ok)
	}
}
