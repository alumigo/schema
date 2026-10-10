package schema

func EmbeddedOptionStructField[T ApplyOption](
	factories func(any) ([]T, bool),
) Option {

	return EmbeddedStructFieldTypeExtractor(factories, func(field Node, t T) error {

		return t.Apply(field)
	})

}
