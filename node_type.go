package schema

func NodeType[T any](node Schema, fn func(T)) {

	values := [...]any{
		node.New().Interface(),
		node.Create(),
	}

	for _, value := range values {

		asserted, ok := value.(T)
		if !ok {
			continue
		}
		fn(asserted)
	}

}
