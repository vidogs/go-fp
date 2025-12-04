package option

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/util"
)

type Option[T any] interface {
	Get() T
	GetOrElse(orElse func() T) T

	AsIterator() iterator.Iterator[T]
	Value(index int) T
	Values() []T
	Len() int
	IsEmpty() bool
	NonEmpty() bool
}

func New[T any](value *T) Option[T] {
	if util.IsNil(value) {
		return NewNone[T]()
	} else {
		return NewSome[T](*value)
	}
}
