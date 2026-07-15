package contrast

import (
	"bytes"
	_ "embed"
	"testing"

	"github.com/xuri/excelize/v2"
)

//go:embed testdata/base.xlsx
var baseFile []byte

//go:embed testdata/compare.xlsx
var compareFile []byte

func genInput(t *testing.T) Input {
	var input Input
	var err error

	input.Base, err = excelize.OpenReader(bytes.NewReader(baseFile))
	if err != nil {
		t.Fatal(err)
	}

	input.Compare, err = excelize.OpenReader(bytes.NewReader(compareFile))
	if err != nil {
		t.Fatal(err)
	}

	return input
}

func assertCatalog(t *testing.T, c CatalogResult, unchanged, modified, added, deleted []string) {
	t.Helper()
	assertCatalogItems(t, "unchanged", c.unchanged, unchanged)
	assertCatalogItems(t, "modified", c.modified, modified)
	assertCatalogItems(t, "added", c.added, added)
	assertCatalogItems(t, "deleted", c.deleted, deleted)
}

func assertCatalogItems(t *testing.T, label string, items []CatalogItemResult, expected []string) {
	t.Helper()
	if len(items) != len(expected) {
		t.Fatalf("%s: expected %d sheets %v, got %d %v", label, len(expected), expected, len(items), catalogItemNames(items))
	}
	for i, item := range items {
		if item.sheetName != expected[i] {
			t.Fatalf("%s[%d]: expected %s, got %s", label, i, expected[i], item.sheetName)
		}
	}
}

func catalogItemNames(items []CatalogItemResult) []string {
	names := make([]string, len(items))
	for i, item := range items {
		names[i] = item.sheetName
	}
	return names
}
