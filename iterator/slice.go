package iterator

type SliceImpl[T any] struct {
	slice  []T
	cursor int
}

func Slice[T any](slice []T) Iterator[T] {
	return &SliceImpl[T]{
		slice:  slice,
		cursor: 0,
	}
}

func (it *SliceImpl[T]) HasNext() bool {
	return it.cursor < len(it.slice)
}

func (it *SliceImpl[T]) Next() T {
	value := it.slice[it.cursor]

	it.cursor++

	return value
}

func (it *SliceImpl[T]) AsIterator() Iterator[T] {
	return it
}

func (it *SliceImpl[T]) Value(index int) T {
	return it.slice[index]
}

func (it *SliceImpl[T]) Values() []T {
	return it.slice
}

func (it *SliceImpl[T]) Len() int {
	return len(it.slice)
}

func (it *SliceImpl[T]) IsEmpty() bool {
	return it.Len() == 0
}

func (it *SliceImpl[T]) NonEmpty() bool {
	return !it.IsEmpty()
}
