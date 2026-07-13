package ints

import (
	"fmt"
	"reflect"
	"strconv"
)

// FromAny converts a value to int64 and sets it on the given reflect.Value field.
func FromAny(fieldRef reflect.Value, from any) error {
	var err error
	tempInt := int64(0)

	switch tmpVal := from.(type) {
	case int:
		tempInt = int64(tmpVal)
	case int64:
		tempInt = tmpVal
	case float32:
		tempInt = int64(tmpVal)
	case float64:
		tempInt = int64(tmpVal)
	case string:
		tempInt, _ = strconv.ParseInt(tmpVal, 10, 64)
	default:
		err = fmt.Errorf("convert int type error[%T %v]", from, from)
	}

	if err != nil {
		return err
	}

	fieldRef.SetInt(tempInt)

	return nil
}

// FromAnyUint converts a value to uint64 and sets it on the given reflect.Value field.
func FromAnyUint(fieldRef reflect.Value, from any) error {
	var err error
	tempUint := uint64(0)

	switch tmpVal := from.(type) {
	case int:
		tempUint = uint64(tmpVal)
	case int64:
		tempUint = uint64(tmpVal)
	case float32:
		tempUint = uint64(tmpVal)
	case float64:
		tempUint = uint64(tmpVal)
	case string:
		tempUint, _ = strconv.ParseUint(tmpVal, 10, 64)
	default:
		err = fmt.Errorf("convert uint type error[%T %v]", from, from)
	}

	if err != nil {
		return err
	}

	fieldRef.SetUint(tempUint)

	return nil
}
