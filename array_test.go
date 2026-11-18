package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArrayInstanceCreation(t *testing.T) {

	{
		instance, ok := NewArray(reflect.TypeOf([5]string{}))
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*[5]string)
		assert.True(t, ok)

		_, ok = instance.Create().([5]string)
		assert.True(t, ok)
	}

}
