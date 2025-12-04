package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSlice(t *testing.T) {
	t.Parallel()

	values := []int{42, 69}

	iter := Slice(values)
	require.True(t, iter.HasNext())
	require.Equal(t, 42, iter.Next())
	require.Equal(t, 69, iter.Next())
	require.Panics(t, func() {
		iter.Next()
	})

	iter2 := Slice(values)

	testNonEmptyIterable(t, iter2, values)
}
