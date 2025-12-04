package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmptyFlatten(t *testing.T) {
	t.Parallel()

	iter := Flatten(Slice([]Iterator[int]{}))

	require.False(t, iter.HasNext())
	require.Panics(t, func() {
		iter.Next()
	})

	testEmptyIterable(t, iter)
}

func TestFlatten(t *testing.T) {
	t.Parallel()

	iter := Flatten(Slice([]Iterator[int]{
		Slice([]int{1, 10}),
		Slice([]int{2, 20}),
	}))
	require.True(t, iter.HasNext())
	require.Equal(t, 1, iter.Next())
	require.Equal(t, 10, iter.Next())
	require.Equal(t, 2, iter.Next())
	require.Equal(t, 20, iter.Next())
	require.Panics(t, func() {
		iter.Next()
	})

	iter2 := Flatten(Slice([]Iterator[int]{
		Slice([]int{1, 10}),
		Slice([]int{2, 20}),
	}))

	testNonEmptyIterator(t, iter2, []int{1, 10, 2, 20})

	iter3 := Flatten(Slice([]Iterator[int]{
		Slice([]int{1, 10}),
		Slice([]int{2, 20}),
	}))

	testNonEmptyIterableValues(t, iter3, []int{1, 10, 2, 20})

	iter4 := Flatten(Slice([]Iterator[int]{
		Slice([]int{1, 10}),
		Slice([]int{2, 20}),
	})).AsIterator()

	testNonEmptyIterator(t, iter4, []int{1, 10, 2, 20})
}
