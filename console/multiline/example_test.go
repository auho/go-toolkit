package multiline

import "fmt"

func ExampleNewBuffer() {
	b := NewBuffer()
	b.PrintNext("line1")
	b.PrintNext("line2")
	for _, line := range b.Content() {
		fmt.Println(line)
	}
	// Output:
	// line1
	// line2
}

func ExampleBuffer_PrintNext() {
	b := NewBuffer()
	n := b.PrintNext("hello")
	fmt.Println(n)
	// Output: 1
}

func ExampleBuffer_CoverAll() {
	b := NewBuffer()
	b.PrintNext("old")
	b.CoverAll([]string{"new1", "new2"})
	for _, line := range b.Content() {
		fmt.Println(line)
	}
	// Output:
	// new1
	// new2
}
