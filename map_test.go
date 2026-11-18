package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMapInstanceCreation(t *testing.T) {

	{
		instance, ok := NewMap(reflect.TypeOf(map[string]int{}))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*map[string]int)
		assert.True(t, ok)

		_, ok = instance.Create().(map[string]int)
		assert.True(t, ok)
	}
	{
		instance, ok := NewMap(reflect.TypeOf(map[string]int{}))
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return &map[string]int{} })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*map[string]int)
		assert.True(t, ok)

		_, ok = instance.Create().(map[string]int)
		assert.True(t, ok)
	}
}
