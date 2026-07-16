package parse

import "fmt"

func ExampleJsonToSliceString() {
	v, _ := JsonToSliceString(`["a","b","c"]`)
	fmt.Println(v)
	// Output: [a b c]
}

func ExampleJsonToSliceInt() {
	v, _ := JsonToSliceInt(`[1,2,3]`)
	fmt.Println(v)
	// Output: [1 2 3]
}

func ExampleSplitToSliceString() {
	v, _ := SplitToSliceString("a,b,c", ",")
	fmt.Println(v)
	// Output: [a b c]
}

func ExampleSplitToSliceInt() {
	v, _ := SplitToSliceInt("1,2,3", ",")
	fmt.Println(v)
	// Output: [1 2 3]
}
