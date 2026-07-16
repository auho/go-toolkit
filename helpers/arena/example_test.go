package arena

import "fmt"

func ExampleNewWrapper() {
	a := NewWrapper()
	s := MakeSlice[int](a, 0, 3)
	s = AppendA(s, 1, a)
	s = AppendA(s, 2, a)
	fmt.Println(s)
	Free(a)
	// Output: [1 2]
}

func ExampleMakeSlice() {
	a := NewWrapper()
	s := MakeSlice[string](a, 2, 2)
	s[0] = "hello"
	s[1] = "world"
	fmt.Println(s)
	Free(a)
	// Output: [hello world]
}

func ExampleAppendA() {
	a := NewWrapper()
	s := MakeSlice[int](a, 0, 0)
	s = AppendA(s, 10, a)
	s = AppendA(s, 20, a)
	fmt.Println(s)
	Free(a)
	// Output: [10 20]
}
