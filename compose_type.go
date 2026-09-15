package schema

import (
	"reflect"
)

type composeType = ComposeType
type ComposeType struct {
	reflectType reflect.Type
}

func NewComposeType(rType reflect.Type) ComposeType {
	return ComposeType{
		reflectType: rType,
	}
}

func (this ComposeType) Type() reflect.Type {

	return this.reflectType
}
