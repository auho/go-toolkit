package mapx

import (
	"sort"

	"github.com/auho/go-toolkit/v3/lang/sortx"
)

func newSortByKey[KT sortx.Key, VT sortx.Value](x map[KT]VT, sortedOrder string) []KT {
	var keys []KT

	for k := range x {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		if sortedOrder == sortx.OrderAsc {
			return keys[i] < keys[j]
		} else {
			return keys[i] > keys[j]
		}
	})

	return keys
}

func newSortByValue[KT sortx.Key, VT sortx.Value](x map[KT]VT, val func(key KT) VT, sortedOrder string) ([]KT, []VT) {
	var keys []KT
	vals := make(map[KT]VT)

	for k := range x {
		keys = append(keys, k)
		vals[k] = val(k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		ki := keys[i]
		kj := keys[j]

		if sortedOrder == sortx.OrderAsc {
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
