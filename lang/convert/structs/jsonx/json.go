package jsonx

import (
	"encoding/json"

	"github.com/auho/go-toolkit/v3/lang/convert/structs/mapx"
)

// JsonToStruct converts a JSON string to a struct.
// s must be a pointer to the target struct type.
func JsonToStruct(s any, from string) (err error) {
	var _m map[string]any
	err = json.Unmarshal([]byte(from), &_m)
	if err != nil {
		return err
	}

	return mapx.MapToStruct(s, _m)
}
