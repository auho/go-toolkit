package structx

import (
	"fmt"
	"reflect"
	"time"
)

func ExampleFromAnyToRef() {
	var t time.Time
	fieldRef := reflect.ValueOf(&t).Elem()
	_ = FromAnyToRef(fieldRef, "2024-01-15 10:30:00")
	fmt.Println(t.Format("2006-01-02 15:04:05"))
	// Output: 2024-01-15 10:30:00
}
