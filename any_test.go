package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnyInstanceCreation(t *testing.T) {

	{
		var a any
		instance, ok := NewAny(reflect.TypeOf(&a).Elem())
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*any)
		assert.True(t, ok)

		ok = instance.Create() == a
		assert.True(t, ok)
	}
	{
		var a any
		instance, ok := NewAny(reflect.TypeOf(&a).Elem())
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return &[5]string{} })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*[5]string)
		assert.True(t, ok)

		ok = instance.Create() == [5]string{}
		assert.True(t, ok)

		_, ok = instance.Create().([5]string)
		assert.True(t, ok)
	}

}
