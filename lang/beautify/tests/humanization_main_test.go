package tests

import (
	"reflect"

	"github.com/auho/go-toolkit/v3/lang/beautify"
)

var _humanizationDecoder = beautify.NewBeautify(&beautify.Humanization{})

func _humanizationFormat(v reflect.Value) string {
	return _humanizationDecoder.Decode(v.Interface())
}
