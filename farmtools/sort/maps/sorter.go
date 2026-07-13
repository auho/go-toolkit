package maps

import (
	"github.com/auho/go-toolkit/v3/farmtools/sort"
)

// SortKeyAsc returns map keys sorted in ascending order.
func SortKeyAsc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT) []KT {
	return newSortByKey(x, sort.SortedOrderAsc)
}

// SortKeyDesc returns map keys sorted in descending order.
func SortKeyDesc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT) []KT {
	return newSortByKey(x, sort.SortedOrderDesc)
}

// SortValueAsc returns map keys and values sorted by value in ascending order.
func SortValueAsc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT) ([]KT, []VT) {
	return newSortByValue(x, func(key KT) VT {
		return x[key]
	}, sort.SortedOrderAsc)
}

// SortValueDesc returns map keys and values sorted by value in descending order.
func SortValueDesc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT) ([]KT, []VT) {
	return newSortByValue(x, func(key KT) VT {
		return x[key]
	}, sort.SortedOrderDesc)
}
