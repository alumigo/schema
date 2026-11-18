package schema

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/gookit/goutil/reflects"
	"github.com/stretchr/testify/assert"
)

func TestInterfaceInstanceCreation(t *testing.T) {
	{
		var data json.Unmarshaler
		instance, ok := NewInterface(reflects.TypeOf(&data).Elem())
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*json.Unmarshaler)
		assert.True(t, ok)

		_, ok = instance.Create().(json.Unmarshaler)
		assert.False(t, ok)

		ok = instance.Implement(reflect.TypeOf(&time.Time{}))
		assert.True(t, ok)
	}
	{
		var data json.Unmarshaler
		instance, ok := NewInterface(reflects.TypeOf(&data).Elem())
		assert.True(t, ok)

		ok = instance.SetNewFactory(func() any { return new(new(time.Time{})) })
		assert.True(t, ok)

		_, ok = instance.New().Interface().(*json.Unmarshaler)
		assert.True(t, ok)

		_, ok = instance.Create().(json.Unmarshaler)
		assert.True(t, ok)

		ok = instance.Implement(reflect.TypeOf(&time.Time{}))
		assert.True(t, ok)
	}

}
