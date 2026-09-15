package embedded

import "github.com/alumigo/schema"

func OptionStructField[T schema.ApplyOption](
	factories func(any) ([]T, bool),
) Option {

	return ResolverStructField(factories, func(field schema.Node, t T) error {

		return t.Apply(field)
	})

}
