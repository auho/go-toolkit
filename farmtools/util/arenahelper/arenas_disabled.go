//go:build !goexperiment.arenas

// Package arenahelper provides a compatibility layer for Go arenas.
// When the goexperiment.arenas build tag is not set, it provides no-op implementations.
package arenahelper

// ArenaWrapper is a no-op wrapper when arenas are disabled.
type ArenaWrapper struct {
}

// NewArenaWrapper creates a new ArenaWrapper.
func NewArenaWrapper() ArenaWrapper {
	return ArenaWrapper{}
}

// Free is a no-op when arenas are disabled.
func Free(_ ArenaWrapper) {
}

// MakeSlice creates a new slice without arena allocation.
func MakeSlice[T any](_ ArenaWrapper, l, c int) []T {
	return make([]T, l, c)
}

// AppendA appends to a slice without arena allocation.
func AppendA[T any](data []T, v T, _ ArenaWrapper) []T {
	return append(data, v)
}
