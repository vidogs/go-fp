package either

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/option"
	"github.com/vidogs/go-fp/util"
)

type LeftImpl[L any, R any] struct {
	left L
}

func Left[L any, R any](left L) Either[L, R] {
	return &LeftImpl[L, R]{
		left: left,
	}
}

func LeftError[R any](left error) Error[R] {
	return &LeftImpl[error, R]{
		left: left,
	}
}

func (e *LeftImpl[L, R]) IsLeft() bool {
	return true
}

func (e *LeftImpl[L, R]) Left() L {
	return e.left
}

func (e *LeftImpl[L, R]) IsRight() bool {
	return false
}

func (e *LeftImpl[L, R]) Right() R {
	panic(ErrEitherIsLeft)
}

func (e *LeftImpl[L, R]) GetOrElse(orElse func() R) R {
	return orElse()
}

func (e *LeftImpl[L, R]) AsOption() option.Option[R] {
	return option.NewNone[R]()
}

func (e *LeftImpl[L, R]) AsIterator() iterator.Iterator[R] {
	return iterator.Empty[R]()
}

func (e *LeftImpl[L, R]) Value(index int) R {
	panic(util.ErrNoValue)
}

func (e *LeftImpl[L, R]) Values() []R {
	return nil
}

func (e *LeftImpl[L, R]) Len() int {
	return 0
}

func (e *LeftImpl[L, R]) IsEmpty() bool {
	return true
}

func (e *LeftImpl[L, R]) NonEmpty() bool {
	return !e.IsEmpty()
}
