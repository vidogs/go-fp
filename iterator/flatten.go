package iterator

import (
	"sync"

	"github.com/vidogs/go-fp/util"
)

type Iterable[T any] interface {
	AsIterator() Iterator[T]
	Value(index int) T
	Values() []T
	Len() int
	IsEmpty() bool
	NonEmpty() bool
}

type FlattenImpl[T any, R Iterable[T]] struct {
	iterator          Iterator[R]
	currentIterator   Iterator[T]
	materialized      []T
	nextMutex         sync.Mutex
	materializedMutex sync.Mutex
}

func Flatten[T any, R Iterable[T]](
	iterator Iterator[R],
) Iterator[T] {
	var currentIterator Iterator[T]

	if iterator.HasNext() {
		currentIterator = iterator.Next().AsIterator()
	}

	return &FlattenImpl[T, R]{
		iterator:          iterator,
		currentIterator:   currentIterator,
		materialized:      nil,
		nextMutex:         sync.Mutex{},
		materializedMutex: sync.Mutex{},
	}
}

func (it *FlattenImpl[T, R]) HasNext() bool {
	if it.currentIterator != nil {
		if it.currentIterator.HasNext() {
			return true
		} else {
			if it.iterator.HasNext() {
				it.nextMutex.Lock()
				defer it.nextMutex.Unlock()

				it.currentIterator = it.iterator.Next().AsIterator()

				return it.currentIterator.HasNext()
			} else {
				return false
			}
		}
	}

	return false
}

func (it *FlattenImpl[T, R]) Next() T {
	if it.currentIterator != nil {
		if it.currentIterator.HasNext() {
			return it.currentIterator.Next()
		} else {
			if it.iterator.HasNext() {
				it.nextMutex.Lock()
				defer it.nextMutex.Unlock()

				it.currentIterator = it.iterator.Next().AsIterator()

				return it.currentIterator.Next()
			} else {
				panic(util.ErrNoValue)
			}
		}
	}

	panic(util.ErrNoValue)
}

func (it *FlattenImpl[T, R]) AsIterator() Iterator[T] {
	return it
}

func (it *FlattenImpl[T, R]) Value(index int) T {
	return it.materialize()[index]
}

func (it *FlattenImpl[T, R]) Values() []T {
	return it.materialize()
}

func (it *FlattenImpl[T, R]) Len() int {
	return len(it.materialize())
}

func (it *FlattenImpl[T, R]) IsEmpty() bool {
	return it.iterator.IsEmpty()
}

func (it *FlattenImpl[T, R]) NonEmpty() bool {
	return !it.IsEmpty()
}

func (it *FlattenImpl[T, R]) materialize() []T {
	it.materializedMutex.Lock()
	defer it.materializedMutex.Unlock()

	if it.materialized == nil {
		it.materialized = make([]T, 0)

		for it.HasNext() {
			it.materialized = append(it.materialized, it.Next())
		}
	}

	return it.materialized
}
