package schema

import (
	"github.com/alumigo/schema/addressable"
)

func EmbeddedStructFieldTypeExtractor[T addressable.Addressable](
	factories func(any) ([]T, bool),
	handler func(Schema, T) error,
) Traverser {

	return func(n Schema) error {

		StrNode, ok := n.(StructSchema)
		if !ok {
			return nil
		}

		var options []T
		value := n.New()
		options, ok = factories(value.Interface())
		if !ok {
			options, ok = factories(value.Elem().Interface())
			if !ok {
				return nil
			}
		}

		structs := map[string]Field{}

		for _, f := range StrNode.Fields(true) {

			FieldA, err := f.Address(value.Elem())
			if err != nil {
				return err
			}
			structs[FieldA.Identifier()] = f
		}

		for _, v := range options {

			val, ok := structs[v.Identifier()]
			if !ok {
				continue
			}
			err := handler(val, v)
			if err != nil {
				return err
			}

		}

		return nil

	}
}
