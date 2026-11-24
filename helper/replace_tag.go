package helper

import (
	"reflect"

	"github.com/fatih/structtag"
	"github.com/samber/lo"
)

func ReplaceTag(replacements map[string]string) func(reflect.StructField) (reflect.StructField, error) {

	return func(field reflect.StructField) (reflect.StructField, error) {

		tags, err := structtag.Parse(string(field.Tag))
		if err != nil {
			return field, err
		}

		resultTags := map[string]*structtag.Tag{}

		for _, tag := range tags.Tags() {

			var existingTag *structtag.Tag

			replacement, ok := replacements[tag.Key]
			if ok {

				existingTag, ok = resultTags[replacement]
				if ok {
					tag.Key = replacement
					existingTag.Options = lo.Uniq(append(existingTag.Options, tag.Options...))

				} else {

					tag.Key = replacement
					resultTags[tag.Key] = tag
				}

			} else {

				existingTag, ok = resultTags[tag.Key]
				if ok {

					tag.Key = existingTag.Key
					existingTag.Options = lo.Uniq(append(existingTag.Options, tag.Options...))

				} else {

					resultTags[tag.Key] = tag
				}
			}

		}

		finalTags := &structtag.Tags{}
		for _, value := range resultTags {
			err = finalTags.Set(value)
			if err != nil {
				return field, err
			}

		}

		field.Tag = reflect.StructTag(finalTags.String())
		return field, nil

	}
}
