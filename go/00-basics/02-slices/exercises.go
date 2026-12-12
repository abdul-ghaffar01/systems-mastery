// Package slicesx holds the Lesson 02 exercises. Replace each panic with your implementation.
package slicesx

// Reverse reverses s in place.
func Reverse[T any](s []T) {
	panic("TODO")
}

// RemoveAt removes the element at index i, preserving order, and returns the shortened slice.
func RemoveAt[T any](s []T, i int) []T {
	panic("TODO")
}

// FilterInPlace keeps only the elements for which keep returns true.
// It must reuse s's backing array and must not allocate.
func FilterInPlace[T any](s []T, keep func(T) bool) []T {
	panic("TODO")
}

// Chunk splits s into consecutive chunks of length size (the last one may be shorter).
// Appending to any returned chunk must not modify s or any other chunk.
// It panics if size < 1.
func Chunk[T any](s []T, size int) [][]T {
	panic("TODO")
}
