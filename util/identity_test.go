package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIdentity(t *testing.T) {
	t.Parallel()

	id := Identity[int](42)

	require.Equal(t, 42, id)
}
