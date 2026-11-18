package schema

import "reflect"

type composeFactory = ComposeFactory

type ComposeFactory struct {
	Schema interface {
		New() reflect.Value
	}

	newFactory func() any
}

func (this *ComposeFactory) SetNewFactory(factory func() any) bool {

	result := factory()

	if reflect.TypeOf(result) == this.Schema.New().Type() {

		this.newFactory = factory
		return true
	}

	return false
}

func (this *ComposeFactory) New() (reflect.Value, bool) {

	if this.newFactory != nil {

		return reflect.ValueOf(this.newFactory()), true
	}

	return reflect.Value{}, false
}
