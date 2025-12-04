package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	t.Parallel()

	makeX2 := func(i int) int {
		return i * 2
	}

	iter := Map(Value(21).AsIterator(), makeX2)
	require.True(t, iter.HasNext())
	require.Equal(t, 42, iter.Next())
	require.Panics(t, func() {
		iter.Next()
	})

	iter2 := Map(Value(21).AsIterator(), makeX2)

	testNonEmptyIterable(t, iter2, []int{42})
}
