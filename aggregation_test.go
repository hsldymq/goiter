package goiter

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestReduce(t *testing.T) {
	foldFunc := func(a int, b int) int {
		return a + b
	}
	actual := Reduce(SliceElems([]int{1, 2, 3}), 0, foldFunc)
	expect := 6
	if expect != actual {
		t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
	}
}

func TestScan(t *testing.T) {
	foldFunc := func(a int, b int) int {
		return a + b
	}
	actual := []int{}
	for each := range Scan(SliceElems([]int{1, 2, 3, 4, 5}), 0, foldFunc) {
		actual = append(actual, each)
	}
	expect := []int{1, 3, 6, 10, 15}
	if !slices.Equal(expect, actual) {
		t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
	}

	type st struct {
		Sum   int
		Count int
	}
	accFunc := func(acc st, v int) st {
		acc.Sum += v
		acc.Count++
		return acc
	}
	actual = []int{}
	for each := range Scan(SliceElems([]int{100, 200, 300, 400, 500}), st{}, accFunc) {
		actual = append(actual, each.Sum/each.Count)
		if each.Sum == 600 {
			break
		}
	}
	expect = []int{100, 150, 200}
	if !slices.Equal(expect, actual) {
		t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
	}
}

func TestCount(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	it := Filter(SliceElems(input), func(v int) bool {
		return v%2 == 0
	})

	expect := 2
	actual := it.Count()
	if actual != expect {
		t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
	}
}

func TestCount2(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	it := Filter2(Slice(input), func(idx int, v int) bool {
		return idx != 0
	})

	expect := 4
	actual := it.Count()
	if actual != expect {
		t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
	}
}

func TestReduce2(t *testing.T) {
	actual := Reduce2(Slice([]int{10, 20, 30}), 0, func(acc, index, value int) int {
		return acc + index + value
	})
	if actual != 63 {
		t.Fatalf("expect: 63, actual: %d", actual)
	}
}

func TestScan2(t *testing.T) {
	actual := slices.Collect(Scan2(Slice([]int{10, 20, 30}), 0, func(acc, index, value int) int {
		return acc + index + value
	}).Seq())
	expect := []int{10, 31, 63}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}
}

func TestToSlice(t *testing.T) {
	actual := ToSlice(Range(1, 4))
	expect := []int{1, 2, 3, 4}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	if empty := ToSlice(Empty[int]()); len(empty) != 0 {
		t.Fatalf("expect empty slice, actual: %v", empty)
	}
}

func TestToMapBy(t *testing.T) {
	type user struct {
		ID   int
		Name string
	}
	actual := ToMapBy(Items(
		user{ID: 1, Name: "alice"},
		user{ID: 2, Name: "bob"},
		user{ID: 1, Name: "alice-updated"},
	), func(u user) int { return u.ID })
	expect := map[int]user{
		1: {ID: 1, Name: "alice-updated"},
		2: {ID: 2, Name: "bob"},
	}
	if !maps.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	empty := ToMapBy(Empty[user](), func(u user) int { return u.ID })
	if empty == nil || len(empty) != 0 {
		t.Fatalf("expect empty non-nil map, actual: %v", empty)
	}
}
