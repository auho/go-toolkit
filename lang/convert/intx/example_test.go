package intx

import "fmt"

func ExampleFromAny() {
	v, _ := FromAny(42)
	fmt.Println(v)

	v, _ = FromAny("123")
	fmt.Println(v)

	v, _ = FromAny("")
	fmt.Println(v)
	// Output:
	// 42
	// 123
	// 0
}

func ExampleFromAnyUint() {
	v, _ := FromAnyUint(42)
	fmt.Println(v)

	v, _ = FromAnyUint("999")
	fmt.Println(v)
	// Output:
	// 42
	// 999
}
