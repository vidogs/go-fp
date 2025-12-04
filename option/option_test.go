package option

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vidogs/go-fp/util"
)

func TestOption(t *testing.T) {
	t.Parallel()

	optNone := New[int](nil)
	require.True(t, optNone.IsEmpty())

	optSome := New[int](util.MakeRef(420))
	require.False(t, optSome.IsEmpty())
}

func TestNone(t *testing.T) {
	t.Parallel()

	opt := NewNone[int]()

	require.PanicsWithValue(t, util.ErrNoValue, func() {
		opt.Get()
	})
	require.Equal(t, 42, opt.GetOrElse(func() int { return 42 }))

	iter := opt.AsIterator()
	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		iter.Next()
	})

	require.Equal(t, 0, opt.Len())
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		opt.Value(0)
	})
	require.Empty(t, opt.Values())
	require.True(t, opt.IsEmpty())
	require.False(t, opt.NonEmpty())
}

func TestSome(t *testing.T) {
	t.Parallel()

	opt := NewSome[int](69)
	require.Equal(t, 69, opt.Get())
	require.Equal(t, 69, opt.GetOrElse(func() int { return 42 }))

	iter := opt.AsIterator()
	require.True(t, iter.HasNext())
	require.Equal(t, 69, iter.Next())

	require.Equal(t, 1, opt.Len())
	require.Equal(t, 69, opt.Value(0))
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		opt.Value(1)
	})
	require.Equal(t, []int{69}, opt.Values())
	require.False(t, opt.IsEmpty())
	require.True(t, opt.NonEmpty())
}
