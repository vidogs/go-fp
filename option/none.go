package option

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/util"
)

type NoneImpl[T any] struct{}

func NewNone[T any]() *NoneImpl[T] {
	return &NoneImpl[T]{}
}

func (o *NoneImpl[T]) Get() T {
	panic(util.ErrNoValue)
}

func (o *NoneImpl[T]) GetOrElse(orElse func() T) T {
	return orElse()
}

func (o *NoneImpl[T]) AsIterator() iterator.Iterator[T] {
	return iterator.Empty[T]()
}

func (o *NoneImpl[T]) Value(index int) T {
	panic(util.ErrNoValue)
}

func (o *NoneImpl[T]) Values() []T {
	return nil
}

func (o *NoneImpl[T]) Len() int {
	return 0
}

func (o *NoneImpl[T]) IsEmpty() bool {
	return true
}

func (o *NoneImpl[T]) NonEmpty() bool {
	return !o.IsEmpty()
}
