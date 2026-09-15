package schema

type FieldComposeIndex struct {
	index int
}

func NewFieldComposeIndex(index int) *FieldComposeIndex {

	return &FieldComposeIndex{
		index: index,
	}
}

func (this *FieldComposeIndex) Index() int {

	return this.index
}
