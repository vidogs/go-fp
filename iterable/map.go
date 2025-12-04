package iterable

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/option"
)

type PipeFunction[T any, I Iterable[T], R any] = func(it I, f func(T) R) Iterable[R]

func PipeCarry[T any, I Iterable[T], R any](pipeFunc PipeFunction[T, I, R], fn func(T) R) PipeFunction[T, I, R] {
	return func(it I, f func(T) R) Iterable[R] {
		return pipeFunc(it, fn)
	}
}

func Flatten[T any, R Iterable[T]](it Iterable[R]) Iterable[T] {
	return iterator.Flatten(it.AsIterator())
}

func Foreach[T any](it Iterable[T], f func(T)) {
	iter := it.AsIterator()

	for iter.HasNext() {
		f(iter.Next())
	}
}

func Map[T any, R any](it Iterable[T], f func(T) R) Iterable[R] {
	return iterator.Map(it.AsIterator(), f)
}

func FlatMap[T any, R any](it Iterable[T], f func(T) Iterable[R]) Iterable[R] {
	return Flatten[R](Map(it, f))
}

func HeadAndTail[T any](it Iterable[T]) (T, Iterable[T]) {
	iter := it.AsIterator()

	return iter.Next(), iter
}

func HeadOptionAndTail[T any](it Iterable[T]) (option.Option[T], Iterable[T]) {
	if it.IsEmpty() {
		return option.NewNone[T](), iterator.Empty[T]()
	} else {
		iter := it.AsIterator()

		return option.NewSome[T](iter.Next()), iter
	}
}

func Tail[T any](it Iterable[T]) Iterable[T] {
	if it.IsEmpty() {
		return iterator.Empty[T]()
	} else {
		iter := it.AsIterator()
		iter.Next()

		return iter
	}
}

func Head[T any](it Iterable[T]) T {
	return it.Value(0)
}

func HeadOption[T any](it Iterable[T]) option.Option[T] {
	if it.IsEmpty() {
		return option.NewNone[T]()
	} else {
		return option.NewSome[T](it.Value(0))
	}
}
