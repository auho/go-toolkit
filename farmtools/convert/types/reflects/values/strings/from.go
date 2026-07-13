package strings

import (
	"fmt"
	"reflect"
	"strconv"
)

// FromAny converts a value to string and sets it on the given reflect.Value field.
func FromAny(fieldRef reflect.Value, from any) error {
	var err error
	tempString := ""

	if from != nil {
		switch tmpVal := from.(type) {
		case string:
			tempString = tmpVal
		case float64:
			tempString = strconv.FormatFloat(tmpVal, 'f', -1, 64)
		default:
			err = fmt.Errorf("convert string type error[%T %v]", from, from)
		}

		if err != nil {
			return err
		}
	}

	fieldRef.SetString(tempString)

	return nil
}
