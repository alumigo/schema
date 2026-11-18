package schema

type Traversers []Traverser

func (this Traversers) Traverse(node Schema) error {

	for _, o := range this {

		err := o(node)

		if err != nil {
			return err
		}
	}

	return nil
}
