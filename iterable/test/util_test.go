package test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vidogs/go-fp/iterable"
	"github.com/vidogs/go-fp/slice"
)

func TestFlatten(t *testing.T) {
	t.Parallel()

	seq := slice.New[slice.Slice[int]](
		slice.New[int](1, 10),
		slice.New[int](2, 20),
	)

	it := iterable.Flatten(seq)
	require.Equal(t, []int{1, 10, 2, 20}, it.Values())
}

func TestForeach(t *testing.T) {
	t.Parallel()

	called := 0

	fn := func(_ int) {
		called++
	}

	iterable.Foreach(slice.New(1, 2, 3), fn)
	require.Equal(t, 3, called)
}

func TestMap(t *testing.T) {
	t.Parallel()

	seq := slice.New(1, 2, 3)

	x2 := func(i int) int {
		return i * 2
	}

	it := iterable.Map(seq, x2)
	require.Equal(t, []int{2, 4, 6}, it.Values())
}

func TestFlatMap(t *testing.T) {
	t.Parallel()

	fn := func(i int) iterable.Iterable[int] {
		return slice.New(i, i*2)
	}

	it := iterable.FlatMap(slice.New(1, 2), fn)
	require.Equal(t, []int{1, 2, 2, 4}, it.Values())
}

func TestEmptyHeadAndTail(t *testing.T) {
	t.Parallel()

	seq := slice.New[int]()

	require.Panics(t, func() {
		_, _ = iterable.HeadAndTail(seq)
	})
}

func TestHeadAndTail(t *testing.T) {
	t.Parallel()

	seq := slice.New(42, 69, 420)

	head, tail := iterable.HeadAndTail(seq)
	require.Equal(t, 42, head)

	head, tail = iterable.HeadAndTail(tail)
	require.Equal(t, 69, head)

	head, tail = iterable.HeadAndTail(tail)
	require.Equal(t, 420, head)

	require.Panics(t, func() {
		_, _ = iterable.HeadAndTail(tail)
	})
}

func TestEmptyHeadOptionAndTail(t *testing.T) {
	t.Parallel()

	seq := slice.New[int]()

	head, tail := iterable.HeadOptionAndTail(seq)
	require.True(t, head.IsEmpty())
	require.True(t, tail.IsEmpty())
}

func TestHeadOptionAndTail(t *testing.T) {
	t.Parallel()

	seq := slice.New(42, 69, 420)

	head, tail := iterable.HeadOptionAndTail(seq)
	require.Equal(t, 42, head.Get())

	head, tail = iterable.HeadOptionAndTail(tail)
	require.Equal(t, 69, head.Get())

	head, _ = iterable.HeadOptionAndTail(tail)
	require.Equal(t, 420, head.Get())

	// @todo fix
	// head, tail = iterable.HeadOptionAndTail(tail)
	// require.True(t, head.IsEmpty())
}

func TestEmptyTail(t *testing.T) {
	t.Parallel()

	seq := slice.New[int]()

	tail := iterable.Tail(seq)
	require.Equal(t, 0, tail.Len())
}

func TestTail(t *testing.T) {
	t.Parallel()

	seq := slice.New(42, 69, 420)

	tail := iterable.Tail(seq)
	require.Equal(t, 69, tail.Value(1))
}

func TestEmptyHead(t *testing.T) {
	t.Parallel()

	seq := slice.New[int]()

	require.Panics(t, func() {
		iterable.Head(seq)
	})
}

func TestHead(t *testing.T) {
	t.Parallel()

	seq := slice.New(42, 69, 420)

	require.Equal(t, 42, iterable.Head(seq))
}

func TestEmptyHeadOption(t *testing.T) {
	t.Parallel()

	seq := slice.New[int]()

	require.True(t, iterable.HeadOption(seq).IsEmpty())
}

func TestHeadOption(t *testing.T) {
	t.Parallel()

	seq := slice.New(42, 69, 420)

	require.Equal(t, 42, iterable.HeadOption(seq).Get())
}
