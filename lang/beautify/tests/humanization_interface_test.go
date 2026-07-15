package tests

import (
	"reflect"
	"testing"
)

func Test_humanizationInterface(t *testing.T) {
	_testHumanizationInterface(t, nil)
}

func Benchmark_humanizationInterface(b *testing.B) {
	_testHumanizationInterface(nil, b)

}

func _testHumanizationInterface(t *testing.T, b *testing.B) {
	_anyMultiPtr3 = &_anyMultiPtr2

	type args struct {
		value reflect.Value
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{"interface struct empty", args{reflect.ValueOf(interfaceStruct{})}, ""},

		{"interface struct with int", args{reflect.ValueOf(interfaceStruct{1, nil})}, ""},

		{"interface with slice", args{reflect.ValueOf(interfaceStruct{_sliceInt, nil})}, ""},
		{"interface with slice 1", args{reflect.ValueOf(struct {
			sliceInt      any
			sliceSliceInt any
		}{_sliceInt, [][]int{_sliceInt}})}, ""},

		{"interface map", args{reflect.ValueOf(interfaceStruct{_mapInt, nil})}, ""},
		{"interface map 1", args{reflect.ValueOf(struct {
			mapIntInt       any
			mapIntMapIntInt any
		}{_mapInt, map[int]map[int]int{1: _mapInt}})}, ""},

		{"interface struct pointer", args{reflect.ValueOf(interfaceStruct{(*structType)(nil), nil})}, ""},
		{"interface struct pointer 1", args{reflect.ValueOf(interfaceStruct{(anyMultiPtr3)(nil), nil})}, ""},
		{"interface struct pointer 2", args{reflect.ValueOf(&struct {
			interfaceStruct        any
			interfaceMultiPointer1 any
			interfaceMultiPointer2 any
			interfaceMultiPointer3 any
			interfaceMultiPointer4 any
			interfaceMultiPointer5 any
		}{_struct, _anyMultiPtr1, _anyMultiPtr2, _anyMultiPtr3, _anyMultiPtr4, _anyMultiPtr5})}, ""},
	}

	for _, tt := range tests {
		if t != nil {
			t.Run(tt.name, func(t *testing.T) {
				if got := _humanizationFormat(tt.args.value); got != tt.want {
					_assert(t, got, tt.want)
				}
			})
		}

		if b != nil {
			b.Run(tt.name, func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					_humanizationFormat(tt.args.value)
				}
			})
		}
	}
}
