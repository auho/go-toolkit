package structx

import (
	"fmt"
	"reflect"
	"time"
)

// FromAnyToRef converts a value to time.Time and sets it on the given reflect.Value field.
func FromAnyToRef(fieldRef reflect.Value, from any) error {
	var err error

	switch fieldRef.Interface().(type) {
	case time.Time:
		switch nv := from.(type) {
		case string:
			timeLayout := "2006-01-02 15:04:05"
			loc, _ := time.LoadLocation("Local")
			nt, _ := time.ParseInLocation(timeLayout, nv, loc)
			fieldRef.Set(reflect.ValueOf(nt))
		case int:
			fieldRef.Set(reflect.ValueOf(time.Unix(int64(nv), 0)))
		case int32:
			fieldRef.Set(reflect.ValueOf(time.Unix(int64(nv), 0)))
		case int64:
			fieldRef.Set(reflect.ValueOf(time.Unix(nv, 0)))
		case float32:
			fieldRef.Set(reflect.ValueOf(time.Unix(int64(nv), 0)))
		case float64:
			fieldRef.Set(reflect.ValueOf(time.Unix(int64(nv), 0)))
		default:
			err = fmt.Errorf("convert time.Time error[%T %v]", from, from)
		}

	default:
		err = fmt.Errorf("convert struct type error[%T %v]", from, from)
	}

	return err
}
