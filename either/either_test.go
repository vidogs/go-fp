package either

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vidogs/go-fp/util"
)

var errTest = errors.New("test error")

func TestEither(t *testing.T) {
	t.Parallel()

	eitherLeft := New[int](nil)
	require.True(t, eitherLeft.IsEmpty())

	eitherRight := New[int](util.MakeRef(420))
	require.False(t, eitherRight.IsEmpty())
}

func TestLeft(t *testing.T) {
	t.Parallel()

	eitherValue := Left[error, int](errTest)

	require.True(t, eitherValue.IsLeft())
	require.ErrorIs(t, eitherValue.Left(), errTest)
	require.False(t, eitherValue.IsRight())
	require.PanicsWithValue(t, ErrEitherIsLeft, func() {
		eitherValue.Right()
	})

	require.Equal(t, 42, eitherValue.GetOrElse(func() int { return 42 }))

	iter := eitherValue.AsIterator()
	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		iter.Next()
	})

	require.Equal(t, 0, eitherValue.Len())
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		eitherValue.Value(0)
	})
	require.Empty(t, eitherValue.Values())
	require.True(t, eitherValue.IsEmpty())
	require.False(t, eitherValue.NonEmpty())

	opt := eitherValue.AsOption()
	require.True(t, opt.IsEmpty())
}

func TestRight(t *testing.T) {
	t.Parallel()

	eitherValue := Right[error, int](42)

	require.False(t, eitherValue.IsLeft())
	require.Equal(t, 42, eitherValue.Right())
	require.True(t, eitherValue.IsRight())
	require.PanicsWithValue(t, ErrEitherIsRight, func() {
		err := eitherValue.Left()
		require.NoError(t, err)
	})

	require.Equal(t, 42, eitherValue.GetOrElse(func() int { return 69 }))

	iter := eitherValue.AsIterator()
	require.True(t, iter.HasNext())
	require.Equal(t, 42, iter.Next())

	require.Equal(t, 1, eitherValue.Len())
	require.Equal(t, 42, eitherValue.Value(0))
	require.PanicsWithValue(t, util.ErrNoValue, func() {
		eitherValue.Value(1)
	})
	require.Equal(t, []int{42}, eitherValue.Values())
	require.False(t, eitherValue.IsEmpty())
	require.True(t, eitherValue.NonEmpty())

	opt := eitherValue.AsOption()
	require.False(t, opt.IsEmpty())
}
