package stringx

import "fmt"

func ExampleFromAny() {
	v, _ := FromAny(42)
	fmt.Println(v)

	v, _ = FromAny([]uint8("hello"))
	fmt.Println(v)

	v, _ = FromAny(3.14)
	fmt.Println(v)
	// Output:
	// 42
	// hello
	// 3.14
}
