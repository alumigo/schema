package schema

type Observers []Traverser

func (this Observers) Observe(node Schema) error {

	for _, o := range this {

		err := o(node)

		if err != nil {
			return err
		}
	}

	return nil
}
