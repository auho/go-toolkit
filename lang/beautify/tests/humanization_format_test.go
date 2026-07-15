package tests

import (
	"reflect"
	"testing"
)

func Test_humanizationFormat(t *testing.T) {
	_testHumanizationFormat(t, nil)
}

func Benchmark_humanizationFormat(b *testing.B) {
	_testHumanizationFormat(nil, b)
}

func _testHumanizationFormat(t *testing.T, b *testing.B) {
	type args struct {
		value reflect.Value
	}

	var structAnyEmpty any = _structEmpty
	var structAny any = _struct
	var structPtrAnyNil any = (*structType)(nil)
	var structPtrAnyEmpty any = &_structEmpty
	var structPtrAny any = &_struct

	tests := []struct {
		name string
		args args
		want string
	}{
		{"bool true", args{reflect.ValueOf(true)}, ""},
		{"uint", args{reflect.ValueOf(1)}, ""},
		{"int", args{reflect.ValueOf(-1)}, ""},
		{"float 32", args{reflect.ValueOf(float32(-1.1))}, ""},
		{"float 64", args{reflect.ValueOf(-1.1)}, ""},
		{"string", args{reflect.ValueOf("s1")}, ""},

		{"struct interface empty", args{reflect.ValueOf(structAnyEmpty)}, ""},
		{"struct interface", args{reflect.ValueOf(structAny)}, ""},
		{"struct pointer interface empty", args{reflect.ValueOf(structPtrAnyEmpty)}, ""},
		{"struct pointer interface nil", args{reflect.ValueOf(structPtrAnyNil)}, ""},
		{"struct pointer interface", args{reflect.ValueOf(structPtrAny)}, ""},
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
