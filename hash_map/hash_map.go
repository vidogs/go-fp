package hash_map

import (
	"github.com/vidogs/go-fp/iterator"
	"github.com/vidogs/go-fp/option"
)

type Entry[K comparable, V any] interface {
	Key() K
	Value() V
}

type EntryImpl[K comparable, V any] struct {
	key   K
	value V
}

func NewEntry[K comparable, V any](key K, value V) Entry[K, V] {
	return &EntryImpl[K, V]{
		key:   key,
		value: value,
	}
}

func (e *EntryImpl[K, V]) Key() K {
	return e.key
}

func (e *EntryImpl[K, V]) Value() V {
	return e.value
}

type HashMap[K comparable, V any] map[K]V

func (m HashMap[K, V]) Set(key K, value V) {
	m[key] = value
}

func (m HashMap[K, V]) Get(key K) V {
	return m[key]
}

func (m HashMap[K, V]) GetOption(key K) option.Option[V] {
	if value, ok := m[key]; ok {
		return option.NewSome[V](value)
	} else {
		return option.NewNone[V]()
	}
}

func (m HashMap[K, V]) Remove(key K) {
	delete(m, key)
}

func (m HashMap[K, V]) Len() int {
	return len(m)
}

func (m HashMap[K, V]) IsEmpty() bool {
	return m.Len() == 0
}

func (m HashMap[K, V]) NonEmpty() bool {
	return !m.IsEmpty()
}

func (m HashMap[K, V]) AsIterator() iterator.Iterator[Entry[K, V]] {
	// @todo
	return nil
}

func (m HashMap[K, V]) Value(index int) Entry[K, V] {
	// @todo
	return nil
}

func (m HashMap[K, V]) Values() []Entry[K, V] {
	// @todo
	return nil
}
