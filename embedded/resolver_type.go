package embedded

import (
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/addressable"
)

func ResolverType[T addressable.Addressable](
	addrFactories func(any) ([]T, bool),
	handler func(schema.Node, T) error,
) Option {

	return func(n schema.Node) error {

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
				err := handler(n, v)
				if err != nil {
					return err
				}
			}

		}

		return nil
	}
}
