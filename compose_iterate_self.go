package schema

type ComposeTraverseSelf struct {
	Schema Schema
}

func (this ComposeTraverseSelf) Traverse(fn Traverser) error {

	return fn(this.Schema)
}
