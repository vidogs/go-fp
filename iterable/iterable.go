package iterable

import (
	"github.com/vidogs/go-fp/iterator"
)

type Iterable[T any] interface {
	AsIterator() iterator.Iterator[T]
	Value(index int) T
	Values() []T
	Len() int
	IsEmpty() bool
	NonEmpty() bool
}
