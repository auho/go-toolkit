//go:build goexperiment.arenas

package arenahelper

import "arena"

// ArenaWrapper wraps an arena.Arena when arenas are enabled.
type ArenaWrapper *arena.Arena

// NewArenaWrapper creates a new arena.Arena.
func NewArenaWrapper() ArenaWrapper {
	return arena.NewArena()
}

// Free frees the arena and all objects allocated within it.
func Free(a ArenaWrapper) {
	if a == nil {
		return
	}
	(*arena.Arena)(a).Free()
}

// MakeSlice creates a slice allocated from the arena, falling back to regular allocation if arena is nil.
func MakeSlice[T any](a ArenaWrapper, l, c int) []T {
	if a == nil {
		return make([]T, l, c)
	}
	return arena.MakeSlice[T](a, l, c)
}

// AppendA appends to a slice using arena allocation when possible.
func AppendA[T any](data []T, v T, a ArenaWrapper) []T {
	if a == nil {
		return append(data, v)
	}
	if len(data) >= cap(data) {
		c := 2 * len(data)
		if c == 0 {
			c = 1
		}
		newData := arena.MakeSlice[T](a, len(data)+1, c)
		copy(newData, data)
		data = newData
		data[len(data)-1] = v
	} else {
		data = append(data, v)
	}
	return data
}
