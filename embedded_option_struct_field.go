package schema

func EmbeddedOptionStructField[T ApplyOption](
	factories func(any) ([]T, bool, error),
) Traverser {

	return EmbeddedStructFieldTypeExtractor(factories, func(field Schema, t T) error {

		return t.Apply(field)
	})

}
