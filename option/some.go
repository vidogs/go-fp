package option

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/util"
)

type SomeImpl[T any] struct {
	value T
}

func NewSome[T any](value T) Option[T] {
	return &SomeImpl[T]{
		value: value,
	}
}

func (o *SomeImpl[T]) Get() T {
	return o.value
}

func (o *SomeImpl[T]) GetOrElse(_ func() T) T {
	return o.Get()
}

func (o *SomeImpl[T]) AsIterator() iterator.Iterator[T] {
	return iterator.Value(o.Get())
}

func (o *SomeImpl[T]) Value(index int) T {
	if index == 0 {
		return o.Get()
	} else {
		panic(util.ErrNoValue)
	}
}

func (o *SomeImpl[T]) Values() []T {
	return []T{o.Get()}
}

func (o *SomeImpl[T]) Len() int {
	return 1
}

func (o *SomeImpl[T]) IsEmpty() bool {
	return false
}

func (o *SomeImpl[T]) NonEmpty() bool {
	return !o.IsEmpty()
}
