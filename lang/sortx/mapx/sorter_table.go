package mapx

import "github.com/auho/go-toolkit/v3/lang/sortx"

// ByFuncAsc returns keys and values sorted by a computed value in ascending order.
func ByFuncAsc[KT sortx.Key, VT sortx.Value](x map[KT]VT, val func(key KT) VT) ([]KT, []VT) {
	return newSortByValue(x, val, sortx.OrderAsc)
}

// ByFuncDesc returns keys and values sorted by a computed value in descending order.
func ByFuncDesc[KT sortx.Key, VT sortx.Value](x map[KT]VT, val func(key KT) VT) ([]KT, []VT) {
	return newSortByValue(x, val, sortx.OrderDesc)
}
