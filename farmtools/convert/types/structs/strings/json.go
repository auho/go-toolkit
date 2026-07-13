package strings

import (
	"encoding/json"

	"github.com/auho/go-toolkit/v3/farmtools/convert/types/structs/maps"
)

// JsonToStruct converts a JSON string to a struct.
// s must be a pointer to the target struct type.
func JsonToStruct(s any, from string) (err error) {
	var _m map[string]any
	err = json.Unmarshal([]byte(from), &_m)
	if err != nil {
		return err
	}

	return maps.MapStringAnyToStruct(s, _m)
}
