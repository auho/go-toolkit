package beautify

import "fmt"

func ExampleConvert() {
	type person struct {
		Name string
		Age  int
	}

	fmt.Println(Convert(person{Name: "Alice", Age: 30}))
	// Output: {"Name": "Alice", "Age": 30}
}

func ExampleNewJson() {
	type person struct {
		Name string
		Age  int
	}

	fmt.Println(NewJson().Format(person{Name: "Alice", Age: 30}))
	// Output: {"Name": Alice, "Age": 30}
}

func ExampleNewMultiline() {
	type person struct {
		Name string
	}

	fmt.Println(NewMultiline().Format(person{Name: "Alice"}))
	// Output:
	// {
	// "Name": Alice
	// }
}
