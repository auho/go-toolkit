package maps

import (
	sort2 "sort"

	"github.com/auho/go-toolkit/v3/farmtools/sort"
)

func newSortByKey[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT, sortedOrder string) []KT {
	var keys []KT

	for k := range x {
		keys = append(keys, k)
	}

	sort2.SliceStable(keys, func(i, j int) bool {
		if sortedOrder == sort.SortedOrderAsc {
			return keys[i] < keys[j]
		} else {
			return keys[i] > keys[j]
		}
	})

	return keys
}

func newSortByValue[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT, val func(key KT) VT, sortedOrder string) ([]KT, []VT) {
	var keys []KT
	vals := make(map[KT]VT)

	for k := range x {
		keys = append(keys, k)
		vals[k] = val(k)
	}

	sort2.SliceStable(keys, func(i, j int) bool {
		ki := keys[i]
		kj := keys[j]

		if sortedOrder == sort.SortedOrderAsc {
			return vals[ki] < vals[kj]
		} else {
			return vals[ki] > vals[kj]
		}
	})

	var newVals []VT
	for _, k := range keys {
		newVals = append(newVals, vals[k])
	}

	return keys, newVals
}