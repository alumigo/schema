package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPointerInstanceCreation(t *testing.T) {

	instance, ok := NewPointer(reflect.TypeOf(new("")))
	assert.True(t, ok)

	//assert.IsType(t, new(""), instance.New().Interface())
	//assert.IsType(t, "", instance.Create())

	_, ok = instance.New().Interface().(**string)
	assert.True(t, ok)

	_, ok = instance.Create().(*string)
	assert.True(t, ok)

}
