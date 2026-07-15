package beautify

var _ Mode = (*Humanization)(nil)

// Humanization implements Mode for human-readable output where string values are quoted.
// It is identical to Json except that StringValue wraps the value in double quotes.
type Humanization struct {
}

// Convert transforms an arbitrary Go value into a human-readable string representation.
func Convert(a any) string {
	return NewFormatter(&Humanization{}).Format(a)
}

func (h *Humanization) Key(s string) string {
	return keySymbol + s + keySymbol
}

func (h *Humanization) BoolValue(s string) string {
	return s
}

func (h *Humanization) IntValue(s string) string {
	return s
}

func (h *Humanization) UintValue(s string) string {
	return s
}

func (h *Humanization) Float32Value(s string) string {
	return s
}

func (h *Humanization) Float64Value(s string) string {
	return s
}

func (h *Humanization) ComplexValue(s string) string {
	return s
}

func (h *Humanization) StringValue(s string) string {
	return keySymbol + s + keySymbol
}

func (h *Humanization) SliceBegin() string {
	return "["
}

func (h *Humanization) SliceEnd() string {
	return "]"
}

func (h *Humanization) SliceValue(s string) string {
	return s
}

func (h *Humanization) SliceValueSeparator() string {
	return ", "
}

func (h *Humanization) SliceSeparator() string {
	return ""
}

func (h *Humanization) MapBegin() string {
	return "{"
}

func (h *Humanization) MapEnd() string {
	return "}"
}

func (h *Humanization) MapKey(s string) string {
	return h.Key(s)
}

// MapKeyLiteral returns the literal value as-is, without additional quoting.
// String values are already quoted by StringValue; numeric/bool values remain unquoted.
func (h *Humanization) MapKeyLiteral(s string) string {
	return s
}

func (h *Humanization) MapValue(s string) string {
	return s
}

func (h *Humanization) MapKeySeparator() string {
	return ": "
}

func (h *Humanization) MapValueSeparator() string {
	return ", "
}

func (h *Humanization) MapSeparator() string {
	return ""
}

func (h *Humanization) StructBegin() string {
	return "{"
}

func (h *Humanization) StructEnd() string {
	return "}"
}

func (h *Humanization) StructField(s string) string {
	return h.Key(s)
}

func (h *Humanization) StructValue(s string) string {
	return s
}

func (h *Humanization) StructFieldSeparator() string {
	return ": "
}

func (h *Humanization) StructValueSeparator() string {
	return ", "
}

func (h *Humanization) StructSeparator() string {
	return ""
}

func (h *Humanization) ChanValue(s string) string {
	return h.Key(s)
}
