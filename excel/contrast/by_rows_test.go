package contrast

import (
	"fmt"
	"testing"
	"time"
)

func TestByRows_CompareFilePath(t *testing.T) {
	input := genInput(t)

	byRows := NewByRows()
	_output, err := byRows.Compare(input)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.rows.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		[]string{"Sheet5"},
		[]string{"Sheet1", "Sheet2", "Sheet3", "Sheet4", "Sheet6"},
		nil, nil)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet1", 5, 9, 0)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet2", 1, 0, 7)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet3", 11, 0, 1)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet4", 5, 0, 1)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet6", 20, 6, 0)
}

func TestByRows_CompareWithDefaultMapping(t *testing.T) {
	input := genInput(t)

	byRows := NewByRows()
	// Use default mapping (no include or exclude)
	_output, err := byRows.CompareWithMapping(input, nil)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.rows.default.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		[]string{"Sheet5"},
		[]string{"Sheet1", "Sheet2", "Sheet3", "Sheet4", "Sheet6"},
		nil, nil)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet1", 5, 9, 0)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet2", 1, 0, 7)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet3", 11, 0, 1)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet4", 5, 0, 1)
	assertByRowsSheet(t, _output.ret.sheets, "Sheet6", 20, 6, 0)
}

func TestByRows_CompareWithDefaultMappingIncludeExclude(t *testing.T) {
	input := genInput(t)

	byRows := NewByRows()
	// Use default mapping, include and exclude some sheets
	mapping := &DefaultMapping{
		IncludeSheets: []string{"Sheet1"}, // only include Sheet1
		ExcludeSheets: []string{},          // exclude no sheets
	}
	_output, err := byRows.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.rows.default.include.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByRowsSheet(t, _output.ret.sheets, "Sheet1", 5, 9, 0)
}

func TestByRows_CompareWithNameMapping(t *testing.T) {
	input := genInput(t)

	byRows := NewByRows()
	// Use name mapping, assume Sheet1 in base file corresponds to Sheet1 in compare file
	mapping := &NameMapping{
		Mappings: map[string]string{
			"Sheet1": "Sheet1",
		},
	}
	_output, err := byRows.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.rows.name.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByRowsSheet(t, _output.ret.sheets, "Sheet1", 5, 9, 0)
}

func TestByRows_CompareWithIndexMapping(t *testing.T) {
	input := genInput(t)

	byRows := NewByRows()
	// Use index mapping, assume first sheet in base file corresponds to first sheet in compare file
	mapping := &IndexMapping{
		Mappings: map[int]int{
			1: 1, // index starts from 1
		},
	}
	_output, err := byRows.CompareWithMapping(input, mapping)
	if err != nil {
		t.Fatal(err)
	}

	err = _output.SaveAs(fmt.Sprintf("./testdata/test.rows.index.%s.xlsx", time.Now().Format("20060102.150405")))
	if err != nil {
		t.Fatal(err)
	}

	assertCatalog(t, _output.ret.catalog,
		nil,
		[]string{"Sheet1"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"},
		[]string{"Sheet2", "Sheet3", "Sheet4", "Sheet5", "Sheet6"})
	assertByRowsSheet(t, _output.ret.sheets, "Sheet1", 5, 9, 0)
}

func assertByRowsSheet(t *testing.T, sheets []ByRowsSheetResult, name string, modified, added, deleted int) {
	t.Helper()
	for _, sheet := range sheets {
		if sheet.sheetName == name {
			if len(sheet.rows.modified) != modified {
				t.Fatalf("sheet %s modifiedRows: expected %d, got %d", name, modified, len(sheet.rows.modified))
			}
			if len(sheet.rows.added) != added {
				t.Fatalf("sheet %s addedRows: expected %d, got %d", name, added, len(sheet.rows.added))
			}
			if len(sheet.rows.deleted) != deleted {
				t.Fatalf("sheet %s deletedRows: expected %d, got %d", name, deleted, len(sheet.rows.deleted))
			}
			return
		}
	}
	t.Fatalf("sheet %s not found in results", name)
}
