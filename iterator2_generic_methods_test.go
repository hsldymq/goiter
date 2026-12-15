//go:build go1.27

package goiter

import (
	"slices"
	"strconv"
	"testing"
)

func TestIterator2_Transform(t *testing.T) {
	got := Slice([]string{"a", "bb"}).Transform(
		func(index int, value string) (string, int) {
			return value, index + len(value)
		},
	).TransformTo(func(s string, n int) string {
		return s + strconv.Itoa(n)
	}).ToSlice()
	if !slices.Equal(got, []string{"a1", "bb3"}) {
		t.Fatalf("Transform returned %v", got)
	}
}

func TestIterator2_TransformTo(t *testing.T) {
	got := Slice([]string{"a", "bb"}).TransformTo(func(index int, value string) string {
		return strconv.Itoa(index) + ":" + value
	}).ToSlice()
	if !slices.Equal(got, []string{"0:a", "1:bb"}) {
		t.Fatalf("TransformTo returned %v", got)
	}
}

func TestIterator2_FlatMap(t *testing.T) {
	got := Slice([][]string{{"a", "b"}, {"c"}}).FlatMap(func(idx int, ss []string) Iterator2[int, string] {
		return SliceElems(ss).Transform2(func(s string) (int, string) {
			return idx, s
		})
	}).TransformTo(func(idx int, s string) string {
		return strconv.Itoa(idx) + ":" + s
	}).ToSlice()
	if !slices.Equal(got, []string{"0:a", "0:b", "1:c"}) {
		t.Fatalf("FlatMap returned %v", got)
	}
}

func TestIterator2_FlatMapTo(t *testing.T) {
	got := Slice([][]string{{"a", "b"}, {"c"}}).FlatMapTo(func(idx int, ss []string) Iterator[string] {
		return SliceElems(ss).Transform(func(s string) string {
			return strconv.Itoa(idx) + ":" + s
		})
	}).ToSlice()
	if !slices.Equal(got, []string{"0:a", "0:b", "1:c"}) {
		t.Fatalf("FlatMapTo returned %v", got)
	}
}

func TestIterator2_Reduce(t *testing.T) {
	got := Slice([]int{10, 20}).Reduce("", func(acc string, index, value int) string {
		return acc + strconv.Itoa(index) + ":" + strconv.Itoa(value) + ";"
	})
	if got != "0:10;1:20;" {
		t.Fatalf("Reduce returned %q", got)
	}
}

func TestIterator2_Scan(t *testing.T) {
	got := Slice([]int{10, 20}).Scan(0, func(acc, index, value int) int {
		return acc + index + value
	}).ToSlice()
	if !slices.Equal(got, []int{10, 31}) {
		t.Fatalf("Scan returned %v", got)
	}
}

func TestIterator2_DistinctBy(t *testing.T) {
	distinct := Map(map[string]int{"one": 1, "uno": 1, "two": 2}).
		DistinctBy(func(_ string, value int) int { return value })
	if distinct.Count() != 2 {
		t.Fatalf("DistinctBy returned %d pairs", distinct.Count())
	}
}
