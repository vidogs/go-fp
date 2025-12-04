package slice

import "github.com/vidogs/go-fp/iterator"

type Slice[T any] []T

func New[T any](values ...T) Slice[T] {
	return values
}

func FromSlice[T any](slice []T) Slice[T] {
	return New[T](slice...)
}

func (s Slice[T]) AsIterator() iterator.Iterator[T] {
	return iterator.Slice(s)
}

func (s Slice[T]) Value(index int) T {
	return s[index]
}

func (s Slice[T]) Values() []T {
	return s
}

func (s Slice[T]) Len() int {
	return len(s)
}

func (s Slice[T]) IsEmpty() bool {
	return s.Len() == 0
}

func (s Slice[T]) NonEmpty() bool {
	return !s.IsEmpty()
}
