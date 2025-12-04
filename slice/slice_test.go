package slice

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmptySlice(t *testing.T) {
	t.Parallel()

	emptySlice := FromSlice[int](nil)

	require.Panics(t, func() {
		emptySlice.Value(0)
	})
	require.Empty(t, emptySlice.Values())
	require.Equal(t, 0, emptySlice.Len())
	require.True(t, emptySlice.IsEmpty())
	require.False(t, emptySlice.NonEmpty())

	iter := emptySlice.AsIterator()
	require.False(t, iter.HasNext())
	require.Panics(t, func() {
		iter.Next()
	})
}

func TestSlice(t *testing.T) {
	t.Parallel()

	seq := New(42, 69)

	require.Equal(t, 42, seq.Value(0))
	require.Equal(t, 69, seq.Value(1))
	require.Panics(t, func() {
		seq.Value(2)
	})
	require.Equal(t, []int{42, 69}, seq.Values())
	require.Equal(t, 2, seq.Len())
	require.False(t, seq.IsEmpty())
	require.True(t, seq.NonEmpty())

	iter := seq.AsIterator()
	require.True(t, iter.HasNext())
	require.Equal(t, 42, iter.Next())
}
