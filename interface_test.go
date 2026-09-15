package schema

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/gookit/goutil/reflects"
	"github.com/stretchr/testify/assert"
)

func TestInterface(t *testing.T) {

	var data json.Unmarshaler
	node, ok := NewAuto(reflects.TypeOf(&data).Elem())
	if !ok {
		assert.True(t, ok)
	}

	iface, ok := schema.(*Interface)
	assert.True(t, ok)

	_, ok = schema.New().Interface().(*json.Unmarshaler)
	assert.True(t, ok)

	_, ok = iface.Create().(json.Unmarshaler)
	assert.False(t, ok)

	ok = iface.Implement(reflect.TypeOf(&time.Time{}))
	assert.True(t, ok)

}
