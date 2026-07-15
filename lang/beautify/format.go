package beautify

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

const keySymbol = `"`

const null = "null"
const boolFalse = "false"
const boolTrue = "true"
const unknownType = "__UNKNOWN_TYPE__"

// Mode defines formatting rules for converting arbitrary Go values into strings.
// Each method controls how a specific type, structural element, or separator is rendered.
type Mode interface {
	Key(string) string

	BoolValue(string) string
	IntValue(string) string
	UintValue(string) string
	Float32Value(string) string
	Float64Value(string) string
	ComplexValue(string) string
	StringValue(string) string

	SliceBegin() string
	SliceEnd() string
	SliceValue(string) string
	SliceValueSeparator() string
	SliceSeparator() string

	MapBegin() string
	MapEnd() string
	MapKey(string) string
	MapKeyLiteral(string) string
	MapValue(string) string
	MapKeySeparator() string
	MapValueSeparator() string
	MapSeparator() string

	StructBegin() string
	StructEnd() string
	StructField(string) string
	StructValue(string) string
	StructFieldSeparator() string
	StructValueSeparator() string
	StructSeparator() string

	ChanValue(string) string
}

type Formatter struct {
	formatter Mode
}

func NewFormatter(m Mode) *Formatter {
	return &Formatter{
		formatter: m,
	}
}

// Format formats an arbitrary Go value into a string using the configured Mode.
func (f *Formatter) Format(a any) string {
	aRef := reflect.ValueOf(a)

	return f.format(aRef)
}

// format dispatches the value to the appropriate handler based on its reflect.Kind.
func (f *Formatter) format(value reflect.Value) string {
	elemKind := value.Kind()

	s := ""
	switch elemKind {
	case reflect.Bool:
		if value.Bool() {
			s = boolTrue
		} else {
			s = boolFalse
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		s = f.formatter.IntValue(strconv.FormatInt(value.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		s = f.formatter.UintValue(strconv.FormatUint(value.Uint(), 10))
	case reflect.Float32:
		s = f.formatter.Float32Value(strconv.FormatFloat(value.Float(), 'f', -1, 32))
	case reflect.Float64:
		s = f.formatter.Float64Value(strconv.FormatFloat(value.Float(), 'f', -1, 64))
	case reflect.Complex64, reflect.Complex128:
		s = f.formatter.ComplexValue(fmt.Sprintf("%v", value))
	case reflect.String:
		s = f.formatter.StringValue(value.String())
	case reflect.Slice, reflect.Array:
		s = f.slice(value)
	case reflect.Map:
		s = f.maps(value)
	case reflect.Struct:
		s = f.structs(value)
	case reflect.Chan:
		s = f.chans(value)
	case reflect.Pointer:
		s = f.pointer(value)
	case reflect.Interface:
		s = f.interfaces(value)
	default:
		s = unknownType
	}

	return s
}

// slice formats a slice or array value, inserting separators between elements.
func (f *Formatter) slice(value reflect.Value) string {
	sep := ""
	_len := value.Len()
	isLiteral := f.isLiteral(value.Type().Elem().Kind())
	if !isLiteral {
		sep = f.formatter.SliceSeparator()
	}

	var ss []string
	ss = append(ss, f.formatter.SliceBegin())

	for i := 0; i < _len; i++ {
		ss = append(ss, f.format(value.Index(i)))
		if i < _len-1 {
			ss = append(ss, f.formatter.SliceValueSeparator())
		}
	}

	ss = append(ss, f.formatter.SliceEnd())

	return strings.Join(ss, sep)
}

// maps formats a map value, using the Mode's key/value formatting and separators.
func (f *Formatter) maps(value reflect.Value) string {
	sep := ""
	isLiteral := f.isLiteral(value.Type().Elem().Kind())
	if !isLiteral {
		sep = f.formatter.MapSeparator()
	}

	var entries []string
	iterator := value.MapRange()
	for iterator.Next() {
		k, isLiteralKey := f.underlyingKindString(iterator.Key())
		v := f.format(iterator.Value())

		var formattedKey string
		if isLiteralKey {
			formattedKey = f.formatter.MapKeyLiteral(k)
		} else {
			formattedKey = f.formatter.MapKey(f.symbolType(k))
		}

		entries = append(entries, formattedKey+f.formatter.MapKeySeparator()+f.formatter.MapValue(v))
	}

	var ss []string
	ss = append(ss, f.formatter.MapBegin())
	for i, entry := range entries {
		ss = append(ss, entry)
		if i < len(entries)-1 {
			ss = append(ss, f.formatter.MapValueSeparator())
		}
	}
	ss = append(ss, f.formatter.MapEnd())

	return strings.Join(ss, sep)
}

// structs formats a struct value, iterating over its exported fields.
func (f *Formatter) structs(value reflect.Value) string {
	_filedNum := value.NumField()
	_valueType := value.Type()

	var ss []string
	ss = append(ss, f.formatter.StructBegin())

	for i := 0; i < _filedNum; i++ {
		fieldElem := value.Field(i)
		fieldName := _valueType.Field(i).Name

		ss = append(ss, f.formatter.StructField(fieldName)+f.formatter.StructFieldSeparator()+f.formatter.StructValue(f.format(fieldElem)))
		if i < _filedNum-1 {
			ss = append(ss, f.formatter.StructValueSeparator())
		}
	}

	ss = append(ss, f.formatter.StructEnd())

	return strings.Join(ss, f.formatter.StructSeparator())
}

// chans formats a channel value as its type name wrapped in angle brackets.
func (f *Formatter) chans(value reflect.Value) string {
	return f.formatter.Key(f.symbolType(value.Type().String()))
}

// pointer handles nil pointers by returning "null", otherwise dereferences and recurses.
func (f *Formatter) pointer(value reflect.Value) string {
	if value.IsNil() {
		return null
	} else {
		return f.format(value.Elem())
	}
}

// interfaces handles interface values, returning "null" for nil interfaces.
func (f *Formatter) interfaces(value reflect.Value) string {
	if value.IsNil() {
		return null
	} else {
		return f.format(value.Elem())
	}
}

// underlyingKindString resolves a value to its string representation, handling pointers, interfaces, and type symbols.
// Returns the string representation and whether the value is a literal type.
// Does not apply symbolType; the caller is responsible for wrapping non-literal values.
func (f *Formatter) underlyingKindString(value reflect.Value) (string, bool) {
	_isLiteral := false

	kind := value.Kind()
	s := ""
	switch {
	case f.isLiteral(kind):
		s = f.format(value)
		_isLiteral = true
	case kind == reflect.Pointer:
		if value.IsNil() {
			s = null
			_isLiteral = true
		} else {
			s, _ = f.underlyingKindString(value.Elem())
			s = f.symbolPointer(s)
		}
	default:
		if value.Type().Kind() == reflect.Interface {
			if value.IsNil() {
				s = null
				_isLiteral = true
			} else {
				s = value.Kind().String()
			}
		} else {
			s = value.Type().String()
		}
	}

	return s, _isLiteral
}

func (f *Formatter) symbolType(s string) string {
	return "<" + s + ">"
}

func (f *Formatter) symbolPointer(s string) string {
	return "*" + s
}

func (f *Formatter) isNumeric(kind reflect.Kind) bool {
	return (kind >= reflect.Int && kind <= reflect.Uint64) || (kind >= reflect.Float32 && kind <= reflect.Complex128)
}

func (f *Formatter) isNumericOrBool(kind reflect.Kind) bool {
	return f.isNumeric(kind) || kind == reflect.Bool
}

func (f *Formatter) isLiteral(kind reflect.Kind) bool {
	return f.isNumericOrBool(kind) || kind == reflect.String
}
