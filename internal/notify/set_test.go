package notify

import "testing"

func TestSetLen(t *testing.T) {
	s := NewSet[int](10)

	if s.Len() != 0 {
		t.Fatal("length of the set should be 0")
	}

	s = NewSetWithValues(1, 2, 3)

	if s.Len() != 3 {
		t.Fatal("length of the set should be 3")
	}
}

func TestSetHas(t *testing.T) {
	s := NewSetWithValues("a", "b")

	if !s.Has("a") {
		t.Fatal("set should contain 'a'")
	}

	if s.Has("c") {
		t.Fatal("set should not contain c")
	}
}

func TestSetAdd(t *testing.T) {
	s := NewSet[string](10)

	s.Add("a")
	if s.Len() != 1 {
		t.Fatal("length of the set should be 1")
	}

	s.Add("a")
	if s.Len() != 1 {
		t.Fatal("length of the set should be 1")
	}
}

func TestSetRemove(t *testing.T) {
	s := NewSetWithValues(1, 2)

	s.Remove(1)
	if s.Len() != 1 || s.Has(1) {
		t.Fatal("length of the set should be 1 and does not contain 1")
	}
}

func TestSetSortedItems(t *testing.T) {
	s := NewSetWithValues(3, 2, 5, 7, 1, 10)
	expectedSlice := []int{1, 2, 3, 5, 7, 10}

	for range 10 {
		res := SortedItems(s)

		if len(res) != len(expectedSlice) {
			t.Fatalf("expected length: %d, actual: %d", len(expectedSlice), len(res))
		}

		for i := 0; i < len(expectedSlice); i++ {
			if expectedSlice[i] != res[i] {
				t.Fatalf("expected item: %d, actual: %d", expectedSlice[i], res[i])
			}
		}
	}
}
