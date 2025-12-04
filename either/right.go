package either

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/option"
	"github.com/vidogs/go-fp/util"
)

type RightImpl[L any, R any] struct {
	right R
}

func Right[L any, R any](right R) Either[L, R] {
	return &RightImpl[L, R]{
		right: right,
	}
}

func RightError[R any](right R) Error[R] {
	return &RightImpl[error, R]{
		right: right,
	}
}

func (e *RightImpl[L, R]) IsLeft() bool {
	return false
}

func (e *RightImpl[L, R]) Left() L {
	panic(ErrEitherIsRight)
}

func (e *RightImpl[L, R]) IsRight() bool {
	return true
}

func (e *RightImpl[L, R]) Right() R {
	return e.right
}

func (e *RightImpl[L, R]) GetOrElse(orElse func() R) R {
	return e.Right()
}

func (e *RightImpl[L, R]) AsOption() option.Option[R] {
	return option.NewSome[R](e.Right())
}

func (e *RightImpl[L, R]) AsIterator() iterator.Iterator[R] {
	return iterator.Value(e.Right())
}

func (e *RightImpl[L, R]) Value(index int) R {
	if index == 0 {
		return e.Right()
	} else {
		panic(util.ErrNoValue)
	}
}

func (e *RightImpl[L, R]) Values() []R {
	return []R{e.Right()}
}

func (e *RightImpl[L, R]) Len() int {
	return 1
}

func (e *RightImpl[L, R]) IsEmpty() bool {
	return false
}

func (e *RightImpl[L, R]) NonEmpty() bool {
	return !e.IsEmpty()
}
