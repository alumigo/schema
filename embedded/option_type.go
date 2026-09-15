package embedded

import "github.com/alumigo/schema"

func OptionType[T schema.ApplyOption](
	factories func(any) ([]T, bool),
) Option {

	return ResolverType(factories, func(field schema.Node, t T) error {

		return t.Apply(field)
	})

}
