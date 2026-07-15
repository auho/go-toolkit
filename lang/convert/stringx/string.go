package stringx

import (
	"fmt"
	"reflect"
	"strconv"
)

// FromAny converts a value of any supported type (string, []uint8, int, int64, float64) to string.
func FromAny(v any) (string, error) {
	var err error
	newV := ""

	switch _v := v.(type) {
	case string:
		newV = _v
	case []uint8:
		newV = string(_v)
	case int:
		newV = strconv.Itoa(_v)
	case int64:
		newV = strconv.FormatInt(_v, 10)
	case float64:
		newV = strconv.FormatFloat(_v, 'f', -1, 64)
	default:
		err = fmt.Errorf("convert string type error[%T %v]", v, v)
	}

	return newV, err
}

// FromAnyToRef converts a value to string and sets it on the given reflect.Value field.
func FromAnyToRef(fieldRef reflect.Value, from any) error {
	if from == nil {
		fieldRef.SetString("")
		return nil
	}

	v, err := FromAny(from)
	if err != nil {
		return err
	}

	fieldRef.SetString(v)

	return nil
}
