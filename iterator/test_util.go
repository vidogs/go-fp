package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func testEmptyIterable[T any, I Iterable[T]](t *testing.T, iter I) {
	t.Helper()

	require.Panics(t, func() {
		iter.Value(0)
	})
	require.Empty(t, iter.Values())
	require.Equal(t, 0, iter.Len())
	require.True(t, iter.IsEmpty())
	require.False(t, iter.NonEmpty())

	iterate := iter.AsIterator()
	require.True(t, iterate.IsEmpty())
	require.Panics(t, func() {
		iterate.Next()
	})
}

func testNonEmptyIterator[T any, I Iterator[T]](t *testing.T, iter I, values []T) {
	t.Helper()

	require.False(t, iter.IsEmpty())

	for _, value := range values {
		require.Equal(t, value, iter.Next())
	}

	require.Panics(t, func() {
		iter.Next()
	})
}

func testNonEmptyIterableValues[T any, I Iterable[T]](t *testing.T, iter I, values []T) {
	t.Helper()

	require.Equal(t, values[0], iter.Value(0))
	require.Panics(t, func() {
		iter.Value(len(values))
	})
	require.Equal(t, values, iter.Values())
	require.Equal(t, len(values), iter.Len())
	require.False(t, iter.IsEmpty())
	require.True(t, iter.NonEmpty())
}

func testNonEmptyIterable[T any, I Iterable[T]](t *testing.T, iter I, values []T) {
	t.Helper()

	testNonEmptyIterator(t, iter.AsIterator(), values)

	testNonEmptyIterableValues(t, iter, values)
}
