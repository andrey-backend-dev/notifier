package notify

import (
	"cmp"
	"maps"
	"slices"
)

type Set[K comparable] struct {
	items map[K]struct{}
}

func NewSet[K comparable](capacity int) *Set[K] {
	return &Set[K]{items: make(map[K]struct{}, capacity)}
}

func NewSetWithValues[K comparable](values ...K) *Set[K] {
	s := Set[K]{items: make(map[K]struct{}, len(values))}

	for _, v := range values {
		s.items[v] = struct{}{}
	}

	return &s
}

func (s *Set[K]) Add(key K) bool {
	if _, ok := s.items[key]; ok {
		return false
	}
	s.items[key] = struct{}{}
	return true
}

func (s *Set[K]) Remove(key K) {
	delete(s.items, key)
}

func (s *Set[K]) Has(key K) bool {
	_, ok := s.items[key]
	return ok
}

func (s *Set[K]) Len() int {
	return len(s.items)
}

func (s *Set[T]) Items() []T {
	out := make([]T, 0, len(s.items))
	for v := range s.items {
		out = append(out, v)
	}
	return out
}

func SortedItems[K cmp.Ordered](s *Set[K]) []K {
	return slices.Sorted(maps.Keys(s.items))
}
