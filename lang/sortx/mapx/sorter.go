package mapx

import (
	"github.com/auho/go-toolkit/v3/lang/sortx"
)

// ByKeyAsc returns map keys sorted in ascending order.
func ByKeyAsc[KT sortx.Key, VT sortx.Value](x map[KT]VT) []KT {
	return newSortByKey(x, sortx.OrderAsc)
}

// ByKeyDesc returns map keys sorted in descending order.
func ByKeyDesc[KT sortx.Key, VT sortx.Value](x map[KT]VT) []KT {
	return newSortByKey(x, sortx.OrderDesc)
}

// ByValueAsc returns map keys and values sorted by value in ascending order.
func ByValueAsc[KT sortx.Key, VT sortx.Value](x map[KT]VT) ([]KT, []VT) {
	return newSortByValue(x, func(key KT) VT {
		return x[key]
	}, sortx.OrderAsc)
}

// ByValueDesc returns map keys and values sorted by value in descending order.
func ByValueDesc[KT sortx.Key, VT sortx.Value](x map[KT]VT) ([]KT, []VT) {
	return newSortByValue(x, func(key KT) VT {
		return x[key]
	}, sortx.OrderDesc)
}
