package option

import "github.com/alumigo/schema"

func NodeOf[Node schema.Node](fn func(Node) error) schema.Option {

	return func(bind schema.Node) error {

		target, ok := bind.(Node)
		if ok {
			return fn(target)
		}

		return nil
	}
}
