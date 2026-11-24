package schema

import (
	"github.com/alumigo/schema/addressable"
)

func EmbeddedTypeExtractor[T addressable.Addressable](
	addrFactories func(any) ([]T, bool, error),
	handler func(Schema, T) error,
) Traverser {

	return func(n Schema) error {

		value := n.New()
		options, ok, err := addrFactories(value.Interface())
		if err != nil {
			return err
		}
		if !ok {
			options, ok, err = addrFactories(value.Elem().Interface())
			if !ok || err != nil {
				return err
			}
		}

		var field addressable.Addressable
		field, err = n.Address(value.Elem())
		if err != nil {
			return err
		}

		for _, v := range options {

			if v.Identifier() == field.Identifier() {
				err = handler(n, v)
				if err != nil {
					return err
				}
			}

		}

		return nil
	}
}
