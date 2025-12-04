package iterator

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vidogs/go-fp/util"
)

func TestEmpty(t *testing.T) {
	t.Parallel()

	iter := Empty[int]()
	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		iter.Next()
	})

	testEmptyIterable(t, iter)
}
