package maps

import "github.com/auho/go-toolkit/v3/farmtools/sort"

// SorterTableAsc returns keys and values sorted by a computed value in ascending order.
func SorterTableAsc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT, val func(key KT) VT) ([]KT, []VT) {
	return newSortByValue(x, val, sort.SortedOrderAsc)
}

// SorterTableDesc returns keys and values sorted by a computed value in descending order.
func SorterTableDesc[KT sort.KeyEntity, VT sort.ValEntity](x map[KT]VT, val func(key KT) VT) ([]KT, []VT) {
	return newSortByValue(x, val, sort.SortedOrderDesc)
}
