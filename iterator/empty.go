package iterator

import "github.com/vidogs/go-fp/util"

type EmptyImpl[T any] struct{}

func Empty[T any]() Iterator[T] {
	return &EmptyImpl[T]{}
}

func (it *EmptyImpl[T]) HasNext() bool {
	return false
}

func (it *EmptyImpl[T]) Next() T {
	panic(util.ErrNoValue)
}

func (it *EmptyImpl[T]) AsIterator() Iterator[T] {
	return it
}

func (it *EmptyImpl[T]) Value(index int) T {
	panic(util.ErrNoValue)
}

func (it *EmptyImpl[T]) Values() []T {
	return nil
}

func (it *EmptyImpl[T]) Len() int {
	return 0
}

func (it *EmptyImpl[T]) IsEmpty() bool {
	return true
}

func (it *EmptyImpl[T]) NonEmpty() bool {
	return !it.IsEmpty()
}
