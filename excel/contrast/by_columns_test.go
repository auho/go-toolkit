package contrast

import (
	"fmt"
	"testing"
	"time"
)

func TestByColumns_CompareFilePath(t *testing.T) {
	input := genInput(t)

	byColumns := NewByColumns()
	_output, err := byColumns.Compare(input)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.columns.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		[]string{"Sheet5"},
		[]string{"Sheet1", "Sheet2", "Sheet3", "Sheet4", "Sheet6"},
		nil, nil)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet1", 9, 0, 0)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet2", 7, 0, 2)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet3", 9, 1, 0)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet4", 7, 0, 2)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet6", 9, 1, 0)
}

func TestByColumns_CompareWithDefaultMapping(t *testing.T) {
	input := genInput(t)

	byColumns := NewByColumns()
	// Use default mapping (no include or exclude)
	_output, err := byColumns.CompareWithMapping(input, nil)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.columns.default.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		[]string{"Sheet5"},
		[]string{"Sheet1", "Sheet2", "Sheet3", "Sheet4", "Sheet6"},
		nil, nil)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet1", 9, 0, 0)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet2", 7, 0, 2)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet3", 9, 1, 0)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet4", 7, 0, 2)
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet6", 9, 1, 0)
}

func TestByColumns_CompareWithDefaultMappingIncludeExclude(t *testing.T) {
	input := genInput(t)

	byColumns := NewByColumns()
	// Use default mapping, include and exclude some sheets
	mapping := &DefaultMapping{
		IncludeSheets: []string{"Sheet1"}, // only include Sheet1
		ExcludeSheets: []string{},          // exclude no sheets
	}
	_output, err := byColumns.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.columns.default.include.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet1", 9, 0, 0)
}

func TestByColumns_CompareWithNameMapping(t *testing.T) {
	input := genInput(t)

	byColumns := NewByColumns()
	// Use name mapping, assume Sheet1 in base file corresponds to Sheet1 in compare file
	mapping := &NameMapping{
		Mappings: map[string]string{
			"Sheet1": "Sheet1",
		},
	}
	_output, err := byColumns.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.columns.name.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet1", 9, 0, 0)
}

func TestByColumns_CompareWithIndexMapping(t *testing.T) {
	input := genInput(t)

	byColumns := NewByColumns()
	// Use index mapping, assume first sheet in base file corresponds to first sheet in compare file
	mapping := &IndexMapping{
		Mappings: map[int]int{
			1: 1, // index starts from 1
		},
	}
	_output, err := byColumns.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.columns.index.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByColumnsSheet(t, _output.ret.sheets, "Sheet1", 9, 0, 0)
}

func assertByColumnsSheet(t *testing.T, sheets []ByColumnsSheetResult, name string, modified, added, deleted int) {
	t.Helper()
	for _, sheet := range sheets {
		if sheet.sheetName == name {
			if len(sheet.columns.modified) != modified {
				t.Fatalf("sheet %s modifiedCols: expected %d, got %d", name, modified, len(sheet.columns.modified))
			}
			if len(sheet.columns.added) != added {
				t.Fatalf("sheet %s addedCols: expected %d, got %d", name, added, len(sheet.columns.added))
			}
			if len(sheet.columns.deleted) != deleted {
				t.Fatalf("sheet %s deletedCols: expected %d, got %d", name, deleted, len(sheet.columns.deleted))
			}
			return
		}
	}
	t.Fatalf("sheet %s not found in results", name)
}
