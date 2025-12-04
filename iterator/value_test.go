package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValue(t *testing.T) {
	t.Parallel()

	values := []int{420}

	iter := Value(values[0])
	require.True(t, iter.HasNext())
	require.Equal(t, 420, iter.Next())
	require.Panics(t, func() {
		iter.Next()
	})

	iter2 := Value(values[0])

	testNonEmptyIterable(t, iter2, values)
}
