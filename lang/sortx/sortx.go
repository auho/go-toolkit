package sortx

// OrderAsc is the ascending sort order constant.
const OrderAsc = "asc"

// OrderDesc is the descending sort order constant.
const OrderDesc = "desc"

// Integer constraint for signed integer types.
type Integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

// Unsigned constraint for unsigned integer types.
type Unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

// Float constraint for floating-point types.
type Float interface {
	~float32 | ~float64
}

// Key constraint for types that can be used as map keys in sorting.
type Key interface {
	Integer | Unsigned | Float | string
}

// Value constraint for types that can be used as map values in sorting.
type Value interface {
	Key
}
