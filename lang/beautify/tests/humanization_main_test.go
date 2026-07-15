package tests

import (
	"reflect"

	"github.com/auho/go-toolkit/v3/lang/beautify"
)

var _humanizationFormatter = beautify.NewFormatter(&beautify.Humanization{})

func _humanizationFormat(v reflect.Value) string {
	return _humanizationFormatter.Format(v.Interface())
}
