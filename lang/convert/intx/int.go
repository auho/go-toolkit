package intx

import (
	"fmt"
	"reflect"
	"strconv"
)

// FromAny converts a value of any supported type (int, int8-64, float32, float64, string) to int.
func FromAny(v any) (int, error) {
	var err error
	newV := 0

	switch _v := v.(type) {
	case int:
		newV = _v
	case int8:
		newV = int(_v)
	case int16:
		newV = int(_v)
	case int32:
		newV = int(_v)
	case int64:
		newV = int(_v)
	case float32:
		newV = int(_v)
	case float64:
		newV = int(_v)
	case string:
		if _v == "" {
			_v = "0"
		}

		newV, err = strconv.Atoi(_v)
		if err != nil {
			err = fmt.Errorf("convert string to int error %w", err)
		}
	default:
		err = fmt.Errorf("convert int type error[%T %v]", v, v)
	}

	return newV, err
}

// FromAnyUint converts a value of any supported type to uint64.
func FromAnyUint(v any) (uint64, error) {
	var err error
	newV := uint64(0)

	switch _v := v.(type) {
	case int:
		newV = uint64(_v)
	case int8:
		newV = uint64(_v)
	case int16:
		newV = uint64(_v)
	case int32:
		newV = uint64(_v)
	case int64:
		newV = uint64(_v)
	case uint:
		newV = uint64(_v)
	case uint8:
		newV = uint64(_v)
	case uint16:
		newV = uint64(_v)
	case uint32:
		newV = uint64(_v)
	case uint64:
		newV = _v
	case float32:
		newV = uint64(_v)
	case float64:
		newV = uint64(_v)
	case string:
		if _v == "" {
			_v = "0"
		}

		newV, err = strconv.ParseUint(_v, 10, 64)
		if err != nil {
			err = fmt.Errorf("convert string to uint error %w", err)
		}
	default:
		err = fmt.Errorf("convert uint type error[%T %v]", v, v)
	}

	return newV, err
}

// FromAnyToRef converts a value to int and sets it on the given reflect.Value field.
func FromAnyToRef(fieldRef reflect.Value, from any) error {
	v, err := FromAny(from)
	if err != nil {
		return err
	}

	fieldRef.SetInt(int64(v))

	return nil
}

// FromAnyUintToRef converts a value to uint64 and sets it on the given reflect.Value field.
func FromAnyUintToRef(fieldRef reflect.Value, from any) error {
	v, err := FromAnyUint(from)
	if err != nil {
		return err
	}

	fieldRef.SetUint(v)

	return nil
}
