package schema

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/alumigo/schema/addressable"
	"github.com/gookit/goutil/reflects"
	"github.com/stretchr/testify/assert"
)

type TestStruct struct {
	Uint32 uint32 `json:"-"`
	TestAnonymous
	*TestAnonymousPtr
	NoTag   bool
	private bool
	Sub     TestSub `json:"sub"`
}

type TestAnonymous struct {
	AnonString string `json:"-"`
}

type TestAnonymousPtr struct {
	AnonStringPtr string `json:"-"`
}

type TestSub struct {
	TestSubString string `json:"-"`
}

var source = ` 
{
  "rune": 16,
  "uint32": 1,
  "any": 1,
  "noTag": true,
  "private": false,
  "slice": [
    1,
    2,
    3
  ],
  "array": [
    11,
    22
  ],
  "time": "2025-02-14T08:00:00+06:00",
  "map": {
    "a": 1
  }
}  
`

func TestNode(t *testing.T) {

	data, ok := NewAuto(reflects.TypeOf(TestStruct{}))
	if !ok {
		t.Error("not ok")
	}
	original := TestStruct{}
	err := json.Unmarshal([]byte(source), &original)
	if err != nil {
		t.Error(err)
	}

	newTagType := data.FieldModify(nil, func(field reflect.StructField) reflect.StructField {

		tags, err := structtag.Parse(string(field.Tag))
		if err != nil {
			panic(err)
		}

		for _, tag := range tags.Tags() {
			if tag.Key == "json" {
				tag.Name = strings.ToLower(field.Name)
			}
		}

		field.Tag = reflect.StructTag(tags.String())
		return field
	})

	placeholder := &TestStruct{}

	newType := newTagType.Type()

	canAddress := reflect.New(newType).CanAddr()

	dest := reflect.NewAt(newTagType.Type(), unsafe.Pointer(placeholder)).Interface()

	err = json.Unmarshal([]byte(source), dest)

	_ = canAddress
	if err != nil {
		t.Error(err)
	}
}

func TestAddress(t *testing.T) {

	node, ok := NewAuto(reflects.TypeOf(TestStruct{}))
	if !ok {
		t.Error("not ok")
	}

	instance := &TestStruct{
		TestAnonymousPtr: &TestAnonymousPtr{},
	}
	instanceRV := reflect.ValueOf(instance).Elem()

	str := schema.(*Struct)

	result, ok := str.Field(0).Address(instanceRV)
	assert.True(t, ok)
	assert.Equal(t, result, addressable.NewPointerX(&instance.Uint32))
	assert.True(t, ok)

	result, ok = str.Field(1).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.TestAnonymous))
	assert.True(t, ok)

	//result, ok = str.Field(1).Pointer(instanceRV)
	//assert.Equal(t, result, NewPointerX(&instance.TestAnonymous.AnonString))
	//assert.True(t, ok)

	result, ok = str.Field(2).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.TestAnonymous.AnonString))
	assert.True(t, ok)

	result, ok = str.Field(3).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.TestAnonymousPtr))
	assert.True(t, ok)

	result, ok = str.Field(4).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.TestAnonymousPtr.AnonStringPtr))
	assert.True(t, ok)

	result, ok = str.Field(5).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.NoTag))
	assert.True(t, ok)

	result, ok = str.Field(6).Address(instanceRV)
	assert.Equal(t, result, addressable.NewPointerX(&instance.private))
	assert.True(t, ok)

	result, ok = str.Field(7).Address(instanceRV)
	assert.True(t, ok)
	assert.Equal(t, result, addressable.NewPointerX(&instance.Sub))

	// type
	assert.Equal(t, str.Field(0).Type(), reflect.TypeOf(instance.Uint32))
	assert.Equal(t, str.Field(1).Type(), reflect.TypeOf(instance.TestAnonymous))
	assert.Equal(t, str.Field(2).Type(), reflect.TypeOf(instance.TestAnonymous.AnonString))
	assert.Equal(t, str.Field(3).Type(), reflect.TypeOf(instance.TestAnonymousPtr))
	assert.Equal(t, str.Field(4).Type(), reflect.TypeOf(instance.TestAnonymousPtr.AnonStringPtr))
	assert.Equal(t, str.Field(5).Type(), reflect.TypeOf(instance.NoTag))
	assert.Equal(t, str.Field(6).Type(), reflect.TypeOf(instance.private))
	assert.Equal(t, str.Field(7).Type(), reflect.TypeOf(instance.Sub))

}

func TestAssign(t *testing.T) {

	node, ok := NewAuto(reflects.TypeOf(TestStruct{}))
	if !ok {
		t.Error("not ok")
	}

	expect := &TestStruct{
		TestAnonymousPtr: &TestAnonymousPtr{},
	}
	instance := &TestStruct{
		TestAnonymousPtr: &TestAnonymousPtr{},
	}

	instanceRV := reflect.ValueOf(instance).Elem()
	str := schema.(*Struct)

	assert.Equal(t, expect, instance)

	{
		expect.Uint32 = 10
		ref := str.Field(0).StructRef(instanceRV).(*uint32)
		*ref = expect.Uint32
		assert.Equal(t, expect, instance)
	}

	{
		expect.TestAnonymous = TestAnonymous{
			AnonString: "str",
		}
		ref := str.Field(1).StructRef(instanceRV).(*TestAnonymous)
		*ref = expect.TestAnonymous
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(1).Pointer(&instanceRV), unsafe.Pointer(&instance.TestAnonymous))
	}

	{
		expect.TestAnonymous.AnonString = "str 2"
		ref := str.Field(2).StructRef(instanceRV).(*string)
		*ref = expect.TestAnonymous.AnonString
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(1).Pointer(&instanceRV), unsafe.Pointer(&instance.TestAnonymous.AnonString))
		//assert.Equal(t, str.Field(2).Pointer(&instanceRV), unsafe.Pointer(&instance.TestAnonymous.AnonString))
	}

	{
		expect.TestAnonymousPtr = &TestAnonymousPtr{
			AnonStringPtr: "ptr str",
		}
		ref := str.Field(3).StructRef(instanceRV).(**TestAnonymousPtr)
		*ref = expect.TestAnonymousPtr
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(3).Pointer(&instanceRV), unsafe.Pointer(&instance.TestAnonymousPtr))
	}

	{
		expect.TestAnonymousPtr.AnonStringPtr = "ptr str 2"
		ref := str.Field(4).StructRef(instanceRV).(*string)
		*ref = expect.TestAnonymousPtr.AnonStringPtr
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(4).Pointer(&instanceRV), unsafe.Pointer(&instance.TestAnonymousPtr.AnonStringPtr))
	}

	{
		expect.NoTag = true
		ref := str.Field(5).StructRef(instanceRV).(*bool)
		*ref = expect.NoTag
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(5).Pointer(&instanceRV), unsafe.Pointer(&instance.NoTag))

	}
	{
		func() {
			defer func() {
				if r := recover(); r != nil {
					expect.private = false
					assert.Equal(t, r, "reflect.StdValue.Interface: cannot return value obtained from unexported field or method")
				}
			}()

			expect.private = true
			ref := str.Field(6).StructRef(instanceRV).(*bool)
			*ref = expect.private
			assert.NotEqual(t, expect, instance)
			//assert.Equal(t, str.Field(6).Pointer(&instanceRV), unsafe.Pointer(&instance.private))
		}()

	}
	{
		expect.Sub = TestSub{
			TestSubString: "sub",
		}
		ref := str.Field(7).StructRef(instanceRV).(*TestSub)
		*ref = expect.Sub
		assert.Equal(t, expect, instance)
		//assert.Equal(t, str.Field(7).Pointer(&instanceRV), unsafe.Pointer(&instance.Sub))

	}

}
