package schema

func EmbeddedOptionType[T ApplyOption](
	factories func(any) ([]T, bool, error),
) Traverser {

	return EmbeddedTypeExtractor(factories, func(field Schema, t T) error {

		return t.Apply(field)
	})

}
