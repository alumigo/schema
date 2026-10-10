package addressable

// Addressable
// represents an identifiable value or field instance using address.
// Implementations are expected to provide a stable identifier that can be used in collections or maps.
type Addressable interface {
	// Identifier
	// returns a unique identity string for the addressable value.
	Identifier() string
}

// Value
// is an Addressable value that can also expose its current underlying data.
type Value interface {
	Addressable
	// Value returns the underlying value held by this addressable object.
	Value() any
}
