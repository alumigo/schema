package schema

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/alumigo/schema/helper"
	"github.com/sanity-io/litter"
	"github.com/stretchr/testify/assert"
)

type FileModifyEmbeddedSub2 struct {
	Public string `body:"public"`
}

type FileModifyEmbeddedSub1 struct {
	Private string `body:"private"`
}
type FileModifyEmbeddedSub2Ptr struct {
	PublicPtr string `body:"publicPtr"`
}

type FileModifyEmbeddedSub1Ptr struct {
	PrivatePtr string `body:"privatePtr"`
}
type FileModifyEmbedded struct {
	FileModifyEmbeddedSub2
	FileModifyEmbeddedSub1
	*FileModifyEmbeddedSub2Ptr
	*FileModifyEmbeddedSub1Ptr
	Production bool `body:"production"`
}

type FileModifyMapped struct {
	Embedded    FileModifyEmbedded  `body:"embedded"`
	EmbeddedPtr *FileModifyEmbedded `body:"embeddedPtr"`
	Data        map[string]string   `body:"data"`
}

func TestJSONDefaultEncoderSegfault(t1 *testing.T) {

	t1.Run("value", func(t *testing.T) {

		target := FileModifyMapped{
			Embedded: FileModifyEmbedded{
				FileModifyEmbeddedSub2Ptr: &FileModifyEmbeddedSub2Ptr{
					PublicPtr: "publicPtr",
				},
				FileModifyEmbeddedSub1Ptr: &FileModifyEmbeddedSub1Ptr{
					PrivatePtr: "privatePtr",
				},
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			EmbeddedPtr: &FileModifyEmbedded{
				FileModifyEmbeddedSub2Ptr: &FileModifyEmbeddedSub2Ptr{
					PublicPtr: "publicPtr",
				},
				FileModifyEmbeddedSub1Ptr: &FileModifyEmbeddedSub1Ptr{
					PrivatePtr: "privatePtr",
				},
				Public:     "public",
				Private:    "private",
				Production: true,
			},

			Data: map[string]string{"a": "a"},
		}

		litter.Dump("target", target)

		b, ok := NewAuto(reflect.TypeOf(target))
		assert.True(t, ok)

		schema, err := b.FieldModify(nil, helper.ReplaceTag(map[string]string{"body": "json"}))
		assert.NoError(t, err)

		litter.Dump("empty", schema.New().Interface())

		rv := reflect.ValueOf(target)
		pointer := reflect.New(rv.Type())
		pointer.Elem().Set(rv)

		unsafePointer := unsafe.Pointer(pointer.Pointer())
		converted := reflect.NewAt(schema.Type(), unsafePointer).Interface()

		litter.Dump("filled", converted)

		jsonConverted, err := json.Marshal(converted)
		assert.NoError(t, err)

		jsonTarget, err := json.Marshal(target)
		assert.NoError(t, err)

		assert.Equal(t, strings.ToLower(string(jsonTarget)), strings.ToLower(string(jsonConverted)))

	})

	t1.Run("ptr", func(t *testing.T) {

		target := &FileModifyMapped{
			Embedded: FileModifyEmbedded{
				FileModifyEmbeddedSub2Ptr: &FileModifyEmbeddedSub2Ptr{
					PublicPtr: "publicPtr",
				},
				FileModifyEmbeddedSub1Ptr: &FileModifyEmbeddedSub1Ptr{
					PrivatePtr: "privatePtr",
				},
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			EmbeddedPtr: &FileModifyEmbedded{
				FileModifyEmbeddedSub2Ptr: &FileModifyEmbeddedSub2Ptr{
					PublicPtr: "publicPtr",
				},
				FileModifyEmbeddedSub1Ptr: &FileModifyEmbeddedSub1Ptr{
					PrivatePtr: "privatePtr",
				},
				Public:     "public",
				Private:    "private",
				Production: true,
			},
			Data: map[string]string{"a": "a"},
		}

		litter.Dump("target", target)

		b, ok := NewAuto(reflect.TypeOf(target))
		assert.True(t, ok)

		schema, err := b.FieldModify(nil, helper.ReplaceTag(map[string]string{"body": "json"}))
		assert.NoError(t, err)

		litter.Dump("empty", schema.New().Interface())

		pointer := reflect.ValueOf(&target)

		unsafePointer := unsafe.Pointer(pointer.Pointer())
		converted := reflect.NewAt(schema.Type(), unsafePointer).Interface()

		litter.Dump("filled", converted)

		jsonConverted, err := json.Marshal(converted)
		assert.NoError(t, err)

		jsonTarget, err := json.Marshal(target)
		assert.NoError(t, err)

		assert.Equal(t, strings.ToLower(string(jsonTarget)), strings.ToLower(string(jsonConverted)))

	})

}
