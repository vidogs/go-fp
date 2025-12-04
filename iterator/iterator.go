package iterator

type Iterator[T any] interface {
	Next() T
	HasNext() bool

	AsIterator() Iterator[T]
	Value(index int) T
	Values() []T
	Len() int
	IsEmpty() bool
	NonEmpty() bool
}
