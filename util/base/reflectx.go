package base

import (
	"reflect"
)

var SliceTypes = []reflect.Kind{
	reflect.Slice,
	reflect.Array,
}

func ResolveValue(in interface{}) interface{} {
	var inV reflect.Value

	if vV, ok := in.(reflect.Value); ok {
		inV = vV
	} else {
		inV = reflect.ValueOf(in)
	}

	if inV.IsValid() {
		if inT := inV.Type(); inT == nil {
			return nil
		}

		switch inV.Kind() {
		case reflect.Ptr, reflect.Interface:
			return ResolveValue(inV.Elem())
		}

		in = inV.Interface()
	}

	return in
}

func IsKind(in interface{}, kinds ...reflect.Kind) bool {
	var inT reflect.Type

	if v, ok := in.(reflect.Value); ok && v.IsValid() {
		inT = v.Type()
	} else if v, ok := in.(reflect.Type); ok {
		inT = v
	} else {
		in = ResolveValue(in)
		inT = reflect.TypeOf(in)
	}

	if inT == nil {
		return false
	}

	for _, k := range kinds {
		if inT.Kind() == k {
			return true
		}
	}

	return false
}

// Returns whether the given value is a slice or array.
func IsArray(in interface{}) bool {
	return IsKind(in, SliceTypes...)
}
