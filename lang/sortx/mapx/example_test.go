package mapx

import "fmt"

func ExampleByKeyAsc() {
	m := map[string]int{"c": 3, "a": 1, "b": 2}
	fmt.Println(ByKeyAsc(m))
	// Output: [a b c]
}

func ExampleByKeyDesc() {
	m := map[string]int{"c": 3, "a": 1, "b": 2}
	fmt.Println(ByKeyDesc(m))
	// Output: [c b a]
}

func ExampleByValueAsc() {
	m := map[string]int{"c": 3, "a": 1, "b": 2}
	keys, vals := ByValueAsc(m)
	fmt.Println(keys)
	fmt.Println(vals)
	// Output:
	// [a b c]
	// [1 2 3]
}

func ExampleByValueDesc() {
	m := map[string]int{"c": 3, "a": 1, "b": 2}
	keys, vals := ByValueDesc(m)
	fmt.Println(keys)
	fmt.Println(vals)
	// Output:
	// [c b a]
	// [3 2 1]
}
