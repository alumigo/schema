package schema

type FieldMap map[string]Field

func (receiver FieldMap) ToNode() map[string]Schema {

	if receiver == nil {
		return nil
	}

	nodes := make(map[string]Schema, len(receiver))

	for key, value := range receiver {
		nodes[key] = value
	}

	return nodes
}
