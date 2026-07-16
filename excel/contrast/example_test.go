package contrast

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

func ExampleNewByColumns() {
	base, _ := excelize.OpenReader(bytes.NewReader(baseFile))
	compare, _ := excelize.OpenReader(bytes.NewReader(compareFile))

	input := Input{Base: base, Compare: compare}
	byColumns := NewByColumns()
	output, err := byColumns.Compare(input)

	fmt.Println(err == nil)
	fmt.Println(len(output.ret.catalog.bothHave) > 0)
	// Output:
	// true
	// true
}

func ExampleNewByRows() {
	base, _ := excelize.OpenReader(bytes.NewReader(baseFile))
	compare, _ := excelize.OpenReader(bytes.NewReader(compareFile))

	input := Input{Base: base, Compare: compare}
	byRows := NewByRows()
	output, err := byRows.Compare(input)

	fmt.Println(err == nil)
	fmt.Println(len(output.ret.catalog.bothHave) > 0)
	// Output:
	// true
	// true
}
