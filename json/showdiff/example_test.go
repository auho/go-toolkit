package showdiff

import "fmt"

func ExampleDiffer_Compare() {
	d := &Differ{}
	left := []byte(`{"a":1,"b":2}`)
	right := []byte(`{"a":1,"b":3}`)

	diff, err := d.Compare(left, right)
	fmt.Println(err == nil)
	fmt.Println(diff != "")
	// Output:
	// true
	// true
}

func ExampleDiffer_CompareAndHead() {
	d := &Differ{}
	left := []byte(`{"a":1,"b":2}`)
	right := []byte(`{"a":1,"b":3}`)

	diff, err := d.CompareAndHead(left, right, 5)
	fmt.Println(err == nil)
	fmt.Println(diff != "")
	// Output:
	// true
	// true
}
