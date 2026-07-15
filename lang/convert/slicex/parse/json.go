package parse

import (
	"encoding/json"

	"github.com/auho/go-toolkit/v3/lang/convert/intx"
	"github.com/auho/go-toolkit/v3/lang/convert/stringx"
)

func JsonToSliceString(from string) ([]string, error) {
	return jsonToSliceAny(from, func(v any) (string, error) {
		return stringx.FromAny(v)
	})
}

func JsonToSliceInt(from string) ([]int, error) {
	return jsonToSliceAny(from, func(v any) (int, error) {
		return intx.FromAny(v)
	})
}

func jsonToSliceAny[E string | int](from string, valueHandler func(v any) (E, error)) ([]E, error) {
	var m []any
	err := json.Unmarshal([]byte(from), &m)
	if err != nil {
		return nil, err
	}

	var nm []E
	for _, item := range m {
		s, err1 := valueHandler(item)
		if err1 != nil {
			return nm, err1
		}

		nm = append(nm, s)
	}

	return nm, nil
}
