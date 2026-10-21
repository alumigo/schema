package schema

import "reflect"

func NewAuto(reflectType reflect.Type) (Schema, bool) {

	for _, f := range Factories() {
		result, ok := f(reflectType)
		if ok {
			return result, true
		}
	}

	return nil, false
}
