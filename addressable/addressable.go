package addressable

type Addressable interface {
	Identifier() string
}

type Value interface {
	Addressable
	Value() any
}
