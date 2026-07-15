package mapx

import (
	"testing"
)

func TestSorter(t *testing.T) {
	m := map[string]int{"2": 2, "3": 3, "1": 1, "4": 4}

	// ByKeyAsc
	sKey := ByKeyAsc[string, int](m)
	if sKey[0] != "1" {
		t.Error("key asc error")
	}

	// ByKeyDesc
	sKey = ByKeyDesc[string, int](m)
	if sKey[0] != "4" {
		t.Error("key desc error")
	}

	// ByValueAsc
	sKey, sVal := ByValueAsc[string, int](m)
	if sKey[0] != "1" {
		t.Error("table asc key error")
	}

	if sVal[0] != 1 {
		t.Error("table asc val error")
	}

	// ByValueDesc
	sKey, sVal = ByValueDesc[string, int](m)
	if sKey[0] != "4" {
		t.Error("table asc key error")
	}

	if sVal[0] != 4 {
		t.Error("table asc val error")
	}
}
