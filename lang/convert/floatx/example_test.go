package floatx

import "fmt"

func ExampleFromAny() {
	v, _ := FromAny(42)
	fmt.Println(v)

	v, _ = FromAny("3.14")
	fmt.Println(v)

	v, _ = FromAny(int64(100))
	fmt.Println(v)
	// Output:
	// 42
	// 3.14
	// 100
}
