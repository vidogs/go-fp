package iterator

type MapImpl[T any, R any] struct {
	iterator Iterator[T]
	f        func(T) R
}

func Map[T any, R any](
	iterator Iterator[T],
	f func(T) R,
) Iterator[R] {
	return &MapImpl[T, R]{
		iterator: iterator,
		f:        f,
	}
}

func (it *MapImpl[T, R]) HasNext() bool {
	return it.iterator.HasNext()
}

func (it *MapImpl[T, R]) Next() R {
	return it.f(it.iterator.Next())
}

func (it *MapImpl[T, R]) AsIterator() Iterator[R] {
	return it
}

func (it *MapImpl[T, R]) Value(index int) R {
	return it.f(it.iterator.Value(index))
}

func (it *MapImpl[T, R]) Values() []R {
	values := make([]R, it.iterator.Len())

	for index, value := range it.iterator.Values() {
		values[index] = it.f(value)
	}

	return values
}

func (it *MapImpl[T, R]) Len() int {
	return it.iterator.Len()
}

func (it *MapImpl[T, R]) IsEmpty() bool {
	return it.iterator.IsEmpty()
}

func (it *MapImpl[T, R]) NonEmpty() bool {
	return !it.IsEmpty()
}
