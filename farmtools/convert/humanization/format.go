package humanization

import (
	"fmt"
	"reflect"
	"strconv"
)

// Convert transforms an arbitrary Go value into a human-readable string representation.
func Convert(a any) string {
	aRef := reflect.ValueOf(a)

	return Format(aRef)
}

// Format formats a reflect.Value into a human-readable string, dispatching by its Kind.
func Format(value reflect.Value) string {
	elemKind := value.Kind()

	s := ""
	switch elemKind {
	case reflect.Bool:
		if value.Bool() {
			s = boolTrue
		} else {
			s = boolFalse
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		s = strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		s = strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32:
		s = strconv.FormatFloat(value.Float(), 'f', -1, 32)
	case reflect.Float64:
		s = strconv.FormatFloat(value.Float(), 'f', -1, 64)
	case reflect.Complex64, reflect.Complex128:
		s = fmt.Sprintf("%v", value)
	case reflect.String:
		s = `"` + value.String() + `"`
	case reflect.Slice, reflect.Array:
		s = formatSlice(value)
	case reflect.Map:
		s = formatMap(value)
	case reflect.Struct:
		s = formatStruct(value)
	case reflect.Chan:
		s = formatChan(value)
	case reflect.Pointer:
		if value.IsNil() {
			s = null
		} else {
			s = Format(value.Elem())
		}
	case reflect.Interface:
		if value.IsNil() {
			s = null
		} else {
			s = Format(value.Elem())
		}
	default:
		s = "__UNKNOWN_TYPE__"
	}

	return s
}