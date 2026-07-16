package mapx

import "fmt"

func ExampleStructToMap() {
	type person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	m, _ := StructToMap(person{Name: "Alice", Age: 30})
	fmt.Println(m["name"])
	fmt.Println(m["age"])
	// Output:
	// Alice
	// 30
}

func ExampleMapToStruct() {
	type person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	var p person
	_ = MapToStruct(&p, map[string]any{"name": "Alice", "age": 30})
	fmt.Println(p.Name)
	fmt.Println(p.Age)
	// Output:
	// Alice
	// 30
}
