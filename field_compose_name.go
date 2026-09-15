package schema

import (
	"reflect"
	"slices"
)

type FieldComposeName struct {
	names []string
}

func NewFieldComposeName(field reflect.StructField) *FieldComposeName {

	return &FieldComposeName{
		names: []string{field.Name},
	}
}

func (this *FieldComposeName) Names() []string {

	return this.names
}

func (this *FieldComposeName) SetNames(names []string) {

	this.names = slices.Clip(names)
}
