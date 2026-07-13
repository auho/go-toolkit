package structs

import (
	"errors"
	"fmt"
	"reflect"
	"time"
)

func FromAny(fieldRef reflect.Value, from interface{}) error {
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
			err = errors.New(fmt.Sprintf("convert time.Time error[%T %v]", from, from))
		}

	default:
		err = errors.New(fmt.Sprintf("convert struct type error[%T %v]", from, from))
	}

	return err
}
