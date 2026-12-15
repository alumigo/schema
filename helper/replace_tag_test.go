package helper

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReplaceTag(t *testing.T) {

	t.Parallel()

	testCases := []struct {
		name     string
		tag      reflect.StructField
		replaces map[string]string
		expect   reflect.StructField
	}{
		{
			name: "basic",
			tag: reflect.StructField{
				Tag: reflect.StructTag(`body:"basic,opt"`),
			},
			replaces: map[string]string{
				"body": "json",
			},
			expect: reflect.StructField{
				Tag: reflect.StructTag(`json:"basic,opt"`),
			},
		},
		{
			name: "exists",
			tag: reflect.StructField{
				Tag: reflect.StructTag(`json:"basic,opt"`),
			},
			replaces: map[string]string{
				"body": "json",
			},
			expect: reflect.StructField{
				Tag: reflect.StructTag(`json:"basic,opt"`),
			},
		},
		{
			name: "multiple",
			tag: reflect.StructField{
				Tag: reflect.StructTag(`body:"basic,opt1" json:"basic,opt2"`),
			},
			replaces: map[string]string{
				"body": "json",
			},
			expect: reflect.StructField{
				Tag: reflect.StructTag(`json:"basic,opt1,opt2"`),
			},
		},
		{
			name: "multiple duplicate",
			tag: reflect.StructField{
				Tag: reflect.StructTag(`body:"basic,opt1" json:"basic,opt2" json:"basic,opt3"`),
			},
			replaces: map[string]string{
				"body": "json",
				"json": "json",
			},
			expect: reflect.StructField{
				Tag: reflect.StructTag(`json:"basic,opt1,opt2,opt3"`),
			},
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			t.Parallel()

			result, err := ReplaceTag(testCase.replaces)(testCase.tag)
			assert.NoError(t, err)
			assert.Equal(t, testCase.expect, result)

		})
	}

}
