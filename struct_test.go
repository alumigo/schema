package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStructInstanceCreation(t *testing.T) {

	{
		instance, ok := NewStruct(reflect.TypeOf(Struct{}))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*Struct)
		assert.True(t, ok)

		_, ok = instance.Create().(Struct)
		assert.True(t, ok)
	}
	{
		instance, ok := NewStruct(reflect.TypeOf(Struct{}))
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return &Struct{} })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*Struct)
		assert.True(t, ok)

		_, ok = instance.Create().(Struct)
		assert.True(t, ok)
	}

}
