package schema

type FieldMap map[string]Field

func (receiver FieldMap) ToNode() map[string]Node {

	if receiver == nil {
		return nil
	}

	nodes := make(map[string]Node, len(receiver))

	for key, value := range receiver {
		nodes[key] = value
	}

	return nodes
}
