package schema

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

type TestStringSuper string

const TestStringSuperA = "A"

type TestStructWithSuper struct {
	String TestStringSuper
}

func TestAuto(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name         string
		argument     reflect.Type
		expectOk     bool
		expectSchema Schema
	}{
		{
			name:     "basic",
			argument: reflect.TypeOf(TestStringSuperA),
			expectOk: true,
			//expectSchema: NewPrimitive(reflect.TypeOf(TestStringSuperA)),
		},
		{
			name:     "struct",
			argument: reflect.TypeOf(TestStructWithSuper{}),
			expectOk: true,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			Sc, ok := NewAuto(testCase.argument)
			assert.Equal(t, testCase.expectOk, ok)
			assert.NotNil(t, Sc)

		})
	}
}
