package schema

import (
	"reflect"
)

type FieldComposeName struct {
	names []FieldName
}

func NewFieldComposeName(field reflect.StructField) *FieldComposeName {

	return &FieldComposeName{
		names: []FieldName{
			{
				Name:   field.Name,
				Labels: []string{"name"},
			},
		},
	}
}

func (this *FieldComposeName) Names() []FieldName {

	return this.names
}

func (this *FieldComposeName) SetNames(names []FieldName) {

	this.names = names
}
