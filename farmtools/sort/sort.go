package sort

const SortedOrderAsc = "asc"
const SortedOrderDesc = "desc"

type Integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~int
}

type Unsigned interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uint
}

type Float interface {
	~float32 | ~float64
}

type KeyEntity interface {
	Integer | Unsigned | Float | string
}

type ValEntity interface {
	KeyEntity
}
