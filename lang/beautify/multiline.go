package beautify

var _ Mode = (*Multiline)(nil)

// Multiline implements Mode for multi-line output (newline-separated).
type Multiline struct {
}

// NewMultiline creates a new Formatter with multi-line formatting.
func NewMultiline() *Formatter {
	return NewFormatter(&Multiline{})
}

func (m *Multiline) Key(s string) string {
	return keySymbol + s + keySymbol
}

func (m *Multiline) BoolValue(s string) string {
	return s
}

func (m *Multiline) IntValue(s string) string {
	return s
}

func (m *Multiline) UintValue(s string) string {
	return s
}

func (m *Multiline) Float32Value(s string) string {
	return s
}

func (m *Multiline) Float64Value(s string) string {
	return s
}

func (m *Multiline) ComplexValue(s string) string {
	return s
}

func (m *Multiline) StringValue(s string) string {
	return s
}

func (m *Multiline) SliceBegin() string {
	return "["
}

func (m *Multiline) SliceEnd() string {
	return "]"
}

func (m *Multiline) SliceValue(s string) string {
	return s
}

func (m *Multiline) SliceValueSeparator() string {
	return ", "
}

func (m *Multiline) SliceSeparator() string {
	return "\n"
}

func (m *Multiline) MapBegin() string {
	return "{"
}

func (m *Multiline) MapEnd() string {
	return "}"
}

func (m *Multiline) MapKey(s string) string {
	return m.Key(s)
}

func (m *Multiline) MapKeyLiteral(s string) string {
	return m.Key(s)
}

func (m *Multiline) MapValue(s string) string {
	return s
}

func (m *Multiline) MapKeySeparator() string {
	return ": "
}

func (m *Multiline) MapValueSeparator() string {
	return ", "
}

func (m *Multiline) MapSeparator() string {
	return "\n"
}

func (m *Multiline) StructBegin() string {
	return "{"
}

func (m *Multiline) StructEnd() string {
	return "}"
}

func (m *Multiline) StructField(s string) string {
	return m.Key(s)
}

func (m *Multiline) StructValue(s string) string {
	return s
}

func (m *Multiline) StructFieldSeparator() string {
	return ": "
}

func (m *Multiline) StructValueSeparator() string {
	return ", "
}

func (m *Multiline) StructSeparator() string {
	return "\n"
}

func (m *Multiline) ChanValue(s string) string {
	return m.Key(s)
}
