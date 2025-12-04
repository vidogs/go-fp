package either

import (
	"errors"

	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/option"
	"github.com/vidogs/go-fp/util"
)

var (
	ErrEitherIsLeft  = errors.New("either is left")
	ErrEitherIsRight = errors.New("either is right")
)

type Either[L any, R any] interface {
	IsLeft() bool
	Left() L
	IsRight() bool
	Right() R
	GetOrElse(orElse func() R) R
	AsOption() option.Option[R]

	AsIterator() iterator.Iterator[R]
	Value(index int) R
	Values() []R
	Len() int
	IsEmpty() bool
	NonEmpty() bool
}

type Error[R any] = Either[error, R]

func New[T any](value *T) Error[T] {
	if util.IsNil(value) {
		return LeftError[T](util.ErrNoValue)
	} else {
		return RightError[T](*value)
	}
}
