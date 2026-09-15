package schema

import (
	"fmt"
	"reflect"

	"github.com/fatih/structtag"
)

type FieldComposeField struct {
	field reflect.StructField
	tag   structtag.Tags
}

func NewFieldComposeField(field reflect.StructField) *FieldComposeField {

	var tags structtag.Tags
	{
		parsed, err := structtag.Parse(string(field.Tag))
		if err != nil {
			// TODO FIX
			fmt.Println("Failed to parse struct tag")
		}
		if parsed != nil {
			tags = *parsed
		}
	}

	return &FieldComposeField{
		field: field,
		tag:   tags,
	}
}

func (this *FieldComposeField) Field() reflect.StructField {

	return this.field
}
