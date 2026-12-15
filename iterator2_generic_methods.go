//go:build go1.27

package goiter

// Transform returns a two-value iterator that applies transformer to every pair.
func (it Iterator2[T1, T2]) Transform[U1, U2 any](transformer func(T1, T2) (U1, U2)) Iterator2[U1, U2] {
	return Transform2(it, transformer)
}

// TransformTo returns a single-value iterator that applies transformer to every pair.
func (it Iterator2[T1, T2]) TransformTo[U any](transformer func(T1, T2) U) Iterator[U] {
	return Transform21(it, transformer)
}

// FlatMap applies transformer to every pair and yields all pairs from the returned iterators in order.
func (it Iterator2[T1, T2]) FlatMap[TOutIter Seq2X[U1, U2], U1, U2 any](transformer func(T1, T2) TOutIter) Iterator2[U1, U2] {
	return FlatMap2(it, transformer)
}

// FlatMapTo applies transformer to every pair and yields all values from the returned single-value iterators in order.
func (it Iterator2[T1, T2]) FlatMapTo[TOutIter SeqX[U], U any](transformer func(T1, T2) TOutIter) Iterator[U] {
	return FlatMap21(it, transformer)
}

// Reduce folds the pairs yielded by it into a single accumulated value.
func (it Iterator2[T1, T2]) Reduce[A any](init A, folder func(A, T1, T2) A) A {
	return Reduce2(it, init, folder)
}

// Scan returns each intermediate accumulated value produced by folder.
func (it Iterator2[T1, T2]) Scan[A any](init A, folder func(A, T1, T2) A) Iterator[A] {
	return Scan2(it, init, folder)
}

// DistinctBy removes duplicate pairs according to the key returned by keySelector.
func (it Iterator2[T1, T2]) DistinctBy[K comparable](keySelector func(T1, T2) K) Iterator2[T1, T2] {
	return Distinct2By(it, keySelector)
}
