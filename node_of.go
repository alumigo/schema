package schema

func NodeOf[Node Schema](fn func(Node) error) Traverser {

	return func(bind Schema) error {

		target, ok := bind.(Node)
		if ok {
			return fn(target)
		}

		return nil
	}
}
