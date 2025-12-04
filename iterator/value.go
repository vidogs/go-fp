package iterator

import "github.com/vidogs/go-fp/util"

type ValueImpl[T any] struct {
	value  T
	cursor int
}

func Value[T any](value T) Iterator[T] {
	return &ValueImpl[T]{
		value:  value,
		cursor: 0,
	}
}

func (it *ValueImpl[T]) HasNext() bool {
	return it.cursor == 0
}

func (it *ValueImpl[T]) Next() T {
	if it.cursor == 0 {
		it.cursor++

		return it.value
	} else {
		panic(util.ErrNoValue)
	}
}

func (it *ValueImpl[T]) AsIterator() Iterator[T] {
	return it
}

func (it *ValueImpl[T]) Value(index int) T {
	if index == 0 {
		return it.value
	} else {
		panic(util.ErrNoValue)
	}
}

func (it *ValueImpl[T]) Values() []T {
	return []T{it.value}
}

func (it *ValueImpl[T]) Len() int {
	return 1
}

func (it *ValueImpl[T]) IsEmpty() bool {
	return false
}

func (it *ValueImpl[T]) NonEmpty() bool {
	return !it.IsEmpty()
}
