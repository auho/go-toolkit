package bytesize

import "fmt"

func ExampleParse() {
	b, _ := Parse("10MB")
	fmt.Println(b.String())

	b, _ = Parse("1.5GiB")
	fmt.Println(b.String())

	b, _ = Parse("500")
	fmt.Println(b.String())
	// Output:
	// 10.00 MB
	// 1.61 GB
	// 500 bytes
}

func ExampleByteSize() {
	b := KB + 500*Byte
	fmt.Println(b.String())
	fmt.Println(b.Bytes())
	// Output:
	// 1.50 KB
	// 1500
}
