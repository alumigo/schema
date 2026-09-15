package embedded

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/addressable"
)

func ResolverStructField[T addressable.Addressable](
	factories func(any) ([]T, bool),
	handler func(schema.Node, T) error,
) Option {

	return func(n schema.Node) error {

		StrNode, ok := n.(schema.StructNode)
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

		structs := map[string]schema.Field{}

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
