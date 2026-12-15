//go:build go1.27

package goiter

import (
	"maps"
	"slices"
	"strconv"
	"testing"
)

func TestIterator_Transform(t *testing.T) {
	got := Items(1, 2, 3).Transform(strconv.Itoa).ToSlice()
	if !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Fatalf("Transform returned %v", got)
	}
}

func TestIterator_Transform2(t *testing.T) {
	got := Items("a", "bb").Transform2(func(s string) (string, int) {
		return s, len(s)
	}).PickV2().ToSlice()
	if !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("Transform2 returned lengths %v", got)
	}
}

func TestIterator_FlatMap(t *testing.T) {
	got := Items([]int{1, 2}, []int{}, []int{3}).FlatMap(slices.Values).ToSlice()
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("FlatMap returned %v", got)
	}
}

func TestIterator_FlatMap2(t *testing.T) {
	got := Items([]string{"a", "b"}, []string{"c"}).
		FlatMap2(slices.All).
		TransformTo(func(idx int, s string) string {
			return strconv.Itoa(idx) + s
		}).ToSlice()
	if !slices.Equal(got, []string{"0a", "1b", "0c"}) {
		t.Fatalf("FlatMap2 returned %v", got)
	}
}

func TestIterator_Reduce(t *testing.T) {
	got := Items(1, 2, 3).Reduce("", func(acc string, value int) string {
		return acc + strconv.Itoa(value)
	})
	if got != "123" {
		t.Fatalf("Reduce returned %q", got)
	}
}

func TestIterator_Scan(t *testing.T) {
	got := Items(1, 2, 3).Scan("", func(acc string, value int) string {
		return acc + strconv.Itoa(value)
	}).ToSlice()
	if !slices.Equal(got, []string{"1", "12", "123"}) {
		t.Fatalf("Scan returned %v", got)
	}
}

func TestIterator_DistinctBy(t *testing.T) {
	type item struct {
		ID   int
		Name string
	}
	got := Items(
		item{ID: 1, Name: "first"},
		item{ID: 1, Name: "duplicate"},
		item{ID: 2, Name: "second"},
	).DistinctBy(func(value item) int { return value.ID }).ToSlice()
	if len(got) != 2 || got[0].Name != "first" || got[1].Name != "second" {
		t.Fatalf("DistinctBy returned %v", got)
	}
}

func TestIterator_Zip(t *testing.T) {
	got := Items(1, 2).Zip(Items("a", "b", "c")).
		TransformTo(func(n int, s string) string {
			return strconv.Itoa(n) + s
		}).ToSlice()
	if !slices.Equal(got, []string{"1a", "2b"}) {
		t.Fatalf("Zip returned %v", got)
	}
}

func TestIterator_ZipAs(t *testing.T) {
	gotExhaust := Items(1, 2).ZipAs(Items("a", "b", "c"), func(z *Zipped[int, string]) string {
		if !z.OK1 {
			return "-" + z.V2
		}
		return strconv.Itoa(z.V1) + z.V2
	}, true).ToSlice()
	if !slices.Equal(gotExhaust, []string{"1a", "2b", "-c"}) {
		t.Fatalf("ZipAs(exhaust=true) returned %v", gotExhaust)
	}

	gotShort := Items(1, 2).ZipAs(Items("a", "b", "c"), func(z *Zipped[int, string]) string {
		return strconv.Itoa(z.V1) + z.V2
	}, false).ToSlice()
	if !slices.Equal(gotShort, []string{"1a", "2b"}) {
		t.Fatalf("ZipAs(exhaust=false) returned %v", gotShort)
	}
}

func TestIterator_OfType(t *testing.T) {
	got := Items[any](1, "a", 2, true).OfType[int]().ToSlice()
	if !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("OfType returned %v", got)
	}
}

func TestIterator_ToMapBy(t *testing.T) {
	type item struct {
		ID   int
		Name string
	}
	got := Items(
		item{ID: 1, Name: "first"},
		item{ID: 2, Name: "second"},
		item{ID: 1, Name: "override"},
	).ToMapBy(func(value item) int { return value.ID })
	expect := map[int]item{
		1: {ID: 1, Name: "override"},
		2: {ID: 2, Name: "second"},
	}
	if !maps.Equal(got, expect) {
		t.Fatalf("ToMapBy returned %v", got)
	}
}
