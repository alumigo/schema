package schema

func EmbeddedOptionType[T ApplyOption](
	factories func(any) ([]T, bool),
) Option {

	return EmbeddedTypeExtractor(factories, func(field Node, t T) error {

		return t.Apply(field)
	})

}
