package parse

import (
	"strings"

	"github.com/auho/go-toolkit/v3/lang/convert/intx"
	"github.com/auho/go-toolkit/v3/lang/convert/stringx"
)

func SplitToSliceString(from string, sep string) ([]string, error) {
	return spiltToSliceAny(from, sep, func(v any) (string, error) {
		return stringx.FromAny(v)
	})
}

func SplitToSliceInt(from string, sep string) ([]int, error) {
	return spiltToSliceAny(from, sep, func(v any) (int, error) {
		return intx.FromAny(v)
	})
}

func spiltToSliceAny[E string | int](from string, sep string, valueHandler func(v any) (E, error)) ([]E, error) {
	ss := strings.Split(from, sep)

	var ns []E
	for _, s := range ss {
		_s, err := valueHandler(s)
		if err != nil {
			return nil, err
		}

		ns = append(ns, _s)
	}

	return ns, nil
}
