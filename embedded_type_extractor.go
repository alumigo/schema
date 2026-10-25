package schema

import (
	"github.com/alumigo/schema/addressable"
)

func EmbeddedTypeExtractor[T addressable.Addressable](
	addrFactories func(any) ([]T, bool),
	handler func(Schema, T) error,
) Traverser {

	return func(n Schema) error {

		value := n.New()
		options, ok := addrFactories(value.Interface())
		if !ok {
			options, ok = addrFactories(value.Elem().Interface())
			if !ok {
				return nil
			}
		}

		FieldA, err := n.Address(value.Elem())
		if err != nil {
			return err
		}

		for _, v := range options {

			if v.Identifier() == FieldA.Identifier() {
				err = handler(n, v)
				if err != nil {
					return err
				}
			}

		}

		return nil
	}
}
