package goiter

import (
    "fmt"
    "maps"
    "slices"
    "testing"
)

func TestPick1(t *testing.T) {
    actual := make([]int, 0, 3)
    for idx := range PickV1(Slice([]int{7, 8, 9})).Seq() {
        actual = append(actual, idx)
    }

    expect := []int{0, 1, 2}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }
}

func TestPick2(t *testing.T) {
    actual := make([]int, 0, 3)
    for v := range PickV2(Slice([]int{7, 8, 9})) {
        actual = append(actual, v)
    }

    expect := []int{7, 8, 9}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }
}

func TestSwap(t *testing.T) {
    input := map[string]int{"1": 1, "2": 2}
    actual := make(map[int]string)
    for val, key := range Swap(Map(input)).Seq() {
        actual[val] = key
    }
    expect := map[int]string{1: "1", 2: "2"}
    if !maps.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }
}

func TestTransform(t *testing.T) {
    transformFunc := func(v int) string {
        return fmt.Sprintf("%d", v)
    }

    actual := make([]string, 0, 3)
    for v := range Transform(SliceElems([]int{1, 2, 3}), transformFunc) {
        actual = append(actual, v)
    }
    expect := []string{"1", "2", "3"}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }

    transformFunc2 := func(v int) int { return v * 2 }
    actual2 := make([]int, 0, 3)
    for v := range SliceElems([]int{1, 2, 3}).Through(transformFunc2) {
        actual2 = append(actual2, v)
    }
    expect2 := []int{2, 4, 6}
    if !slices.Equal(expect2, actual2) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect2, actual2))
    }

    actual = make([]string, 0, 2)
    i := 0
    for v := range Transform(SliceElems([]int{1, 2, 3}), transformFunc) {
        actual = append(actual, v)
        i++
        if i >= 2 {
            break
        }
    }
    expect = []string{"1", "2"}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }
}

func TestTransform2(t *testing.T) {
    transformFunc := func(k int, v int) (string, string) {
        return fmt.Sprintf("%d", k+10), fmt.Sprintf("%d", v+100)
    }

    actualV1 := make([]string, 0, 3)
    actualV2 := make([]string, 0, 3)
    for v1, v2 := range Transform2(Slice([]int{1, 2, 3}), transformFunc) {
        actualV1 = append(actualV1, v1)
        actualV2 = append(actualV2, v2)
    }
    expectV1 := []string{"10", "11", "12"}
    if !slices.Equal(expectV1, actualV1) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV1, actualV1))
    }
    expectV2 := []string{"101", "102", "103"}
    if !slices.Equal(expectV2, actualV2) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV2, actualV2))
    }

    transformFunc2 := func(v1 int, v2 int) (int, int) { return v1 * 10, v2 * 100 }
    actualV21 := make([]int, 0, 3)
    actualV22 := make([]int, 0, 3)
    for v1, v2 := range Slice([]int{1, 2, 3}).Through(transformFunc2) {
        actualV21 = append(actualV21, v1)
        actualV22 = append(actualV22, v2)
    }
    expectV21 := []int{0, 10, 20}
    if !slices.Equal(expectV21, actualV21) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV21, actualV21))
    }
    expectV22 := []int{100, 200, 300}
    if !slices.Equal(expectV22, actualV22) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV22, actualV22))
    }

    actualV2 = make([]string, 0, 3)
    i := 0
    for _, v := range Transform2(Slice([]int{1, 2, 3}), transformFunc) {
        actualV2 = append(actualV2, v)
        i++
        if i >= 2 {
            break
        }
    }
    expectV2 = []string{"101", "102"}
    if !slices.Equal(expectV2, actualV2) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV2, actualV2))
    }
}

func TestTransform12(t *testing.T) {
    transformFunc := func(v int) (int, string) {
        return v + 10, fmt.Sprintf("%d", v)
    }

    actualV1 := make([]int, 0, 3)
    actualV2 := make([]string, 0, 3)
    for v1, v2 := range Transform12(SliceElems([]int{1, 2, 3}), transformFunc) {
        actualV1 = append(actualV1, v1)
        actualV2 = append(actualV2, v2)
    }
    expectV1 := []int{11, 12, 13}
    if !slices.Equal(expectV1, actualV1) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV1, actualV1))
    }
    expectV2 := []string{"1", "2", "3"}
    if !slices.Equal(expectV2, actualV2) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV2, actualV2))
    }

    actualV1 = make([]int, 0, 3)
    i := 0
    for v1, _ := range Transform12(SliceElems([]int{1, 2, 3}), transformFunc) {
        actualV1 = append(actualV1, v1)
        i++
        if i >= 2 {
            break
        }
    }
    expectV1 = []int{11, 12}
    if !slices.Equal(expectV1, actualV1) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expectV1, actualV1))
    }
}

func TestTransform21(t *testing.T) {
    transformFunc := func(k int, v int) string {
        return fmt.Sprintf("%d_%d", k, v)
    }

    actual := make([]string, 0, 3)
    for v := range Transform21(Slice([]int{1, 2, 3}), transformFunc) {
        actual = append(actual, v)
    }
    expect := []string{"0_1", "1_2", "2_3"}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }

    actual = make([]string, 0, 3)
    i := 0
    for v := range Transform21(Slice([]int{1, 2, 3}), transformFunc) {
        actual = append(actual, v)
        i++
        if i >= 2 {
            break
        }
    }
    expect = []string{"0_1", "1_2"}
    if !slices.Equal(expect, actual) {
        t.Fatal(fmt.Sprintf("expect: %v, actual: %v", expect, actual))
    }
}

func TestFlatMap(t *testing.T) {
	actual := slices.Collect(FlatMap(Items(0, 1, 2, 3), func(n int) Iterator[int] {
		if n == 0 {
			return nil
		}
		return Range(1, n)
	}).Seq())
	expect := []int{1, 1, 2, 1, 2, 3}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	// early break
	actual = nil
	for v := range FlatMap(Items([]int{1, 2}, []int{3, 4}), slices.Values) {
		actual = append(actual, v)
		if len(actual) == 3 {
			break
		}
	}
	expect = []int{1, 2, 3}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}
}

func TestFlatMap2(t *testing.T) {
	actual := make([]Combined[int, string], 0, 4)
	it := FlatMap2(Slice([][]string{{}, {"a", "b"}, {"c"}}), func(idx int, ss []string) Iterator2[int, string] {
		if len(ss) == 0 {
			return nil
		}
		return Transform12(SliceElems(ss), func(s string) (int, string) {
			return idx, s
		})
	})
	for k, v := range it {
		actual = append(actual, Combined[int, string]{V1: k, V2: v})
	}
	expect := []Combined[int, string]{
		{V1: 1, V2: "a"},
		{V1: 1, V2: "b"},
		{V1: 2, V2: "c"},
	}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	// early break
	actual = nil
	for k, v := range it {
		actual = append(actual, Combined[int, string]{V1: k, V2: v})
		if len(actual) == 2 {
			break
		}
	}
	if !slices.Equal(expect[:2], actual) {
		t.Fatalf("expect: %v, actual: %v", expect[:2], actual)
	}
}

func TestFlatMap12(t *testing.T) {
	actual := make([]Combined[int, string], 0, 3)
	it := FlatMap12(Items([]string(nil), []string{"a", "b"}, []string{"c"}), slices.All)
	for k, v := range it {
		actual = append(actual, Combined[int, string]{V1: k, V2: v})
	}
	expect := []Combined[int, string]{
		{V1: 0, V2: "a"},
		{V1: 1, V2: "b"},
		{V1: 0, V2: "c"},
	}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	// nil sub-iterator & early break
	actual = nil
	it2 := FlatMap12(Items(0, 1, 2), func(n int) Iterator2[int, int] {
		if n == 0 {
			return nil
		}
		return Transform12(Range(1, n), func(v int) (int, int) {
			return n, v
		})
	})
	for k, v := range it2 {
		actual = append(actual, Combined[int, string]{V1: k, V2: fmt.Sprintf("%d", v)})
		if len(actual) == 2 {
			break
		}
	}
	expect2 := []Combined[int, string]{
		{V1: 1, V2: "1"},
		{V1: 2, V2: "1"},
	}
	if !slices.Equal(expect2, actual) {
		t.Fatalf("expect: %v, actual: %v", expect2, actual)
	}
}

func TestFlatMap21(t *testing.T) {
	it := FlatMap21(Slice([][]string{{}, {"a", "b"}, {"c"}}), func(idx int, ss []string) Iterator[string] {
		if len(ss) == 0 {
			return nil
		}
		return Transform(SliceElems(ss), func(s string) string {
			return fmt.Sprintf("%d:%s", idx, s)
		})
	})
	actual := slices.Collect(it.Seq())
	expect := []string{"1:a", "1:b", "2:c"}
	if !slices.Equal(expect, actual) {
		t.Fatalf("expect: %v, actual: %v", expect, actual)
	}

	// early break
	actual = nil
	for v := range it {
		actual = append(actual, v)
		if len(actual) == 2 {
			break
		}
	}
	if !slices.Equal(expect[:2], actual) {
		t.Fatalf("expect: %v, actual: %v", expect[:2], actual)
	}
}
