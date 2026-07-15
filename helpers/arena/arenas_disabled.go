//go:build !goexperiment.arenas

// Package arena provides a compatibility layer for Go arenas.
// When the goexperiment.arenas build tag is not set, it provides no-op implementations.
package arena

// Wrapper is a no-op wrapper when arenas are disabled.
type Wrapper struct {
}

// NewWrapper creates a new ArenaWrapper.
func NewWrapper() Wrapper {
	return Wrapper{}
}

// Free is a no-op when arenas are disabled.
func Free(_ Wrapper) {
}

// MakeSlice creates a new slice without arena allocation.
func MakeSlice[T any](_ Wrapper, l, c int) []T {
	return make([]T, l, c)
}

// AppendA appends to a slice without arena allocation.
func AppendA[T any](data []T, v T, _ Wrapper) []T {
	return append(data, v)
}
