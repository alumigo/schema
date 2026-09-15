package addressable

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Pointer struct {
	Ptr  unsafe.Pointer
	Type reflect.Type
}

func NewPointer[T any](Ptr *T) *Pointer {

	return NewPointerFromUnsafe(unsafe.Pointer(Ptr), reflect.TypeOf(Ptr))
}

func NewPointerFromReflectValue(Ptr reflect.Value) (*Pointer, error) {

	if !Ptr.CanAddr() {
		return nil, fmt.Errorf("value is not addressable: cannot get address from non-addressable reflect.StdValue of type %s", Ptr.Type())
	}

	address := Ptr.Addr()
	return NewPointerFromUnsafe(address.UnsafePointer(), address.Type()), nil
}

func NewPointerFromUnsafe(Ptr unsafe.Pointer, Type reflect.Type) *Pointer {

	return &Pointer{
		Ptr:  Ptr,
		Type: Type,
	}
}

func (this *Pointer) Identifier() string {

	return fmt.Sprintf("%p:%s", this.Ptr, this.Type.String())
}
