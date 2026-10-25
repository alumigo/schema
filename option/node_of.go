package option

import "github.com/alumigo/schema"

func NodeOf[Node schema.Schema](fn func(Node) error) schema.Traverser {

	return func(bind schema.Schema) error {

		target, ok := bind.(Node)
		if ok {
			return fn(target)
		}

		return nil
	}
}
