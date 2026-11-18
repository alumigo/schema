package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPointerInstanceCreation(t *testing.T) {

	{
		instance, ok := NewPointer(reflect.TypeOf(new("")))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(**string)
		assert.True(t, ok)

		_, ok = instance.Create().(*string)
		assert.True(t, ok)
	}
	{
		instance, ok := NewPointer(reflect.TypeOf(new("")))
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return new(new("abc")) })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(**string)
		assert.True(t, ok)

		_, ok = instance.Create().(*string)
		assert.True(t, ok)
	}

}
