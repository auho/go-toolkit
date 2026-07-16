package jsonx

import "fmt"

func ExampleJsonToStruct() {
	type person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	var p person
	_ = JsonToStruct(&p, `{"name":"Alice","age":30}`)
	fmt.Println(p.Name)
	fmt.Println(p.Age)
	// Output:
	// Alice
	// 30
}
