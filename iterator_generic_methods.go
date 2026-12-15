//go:build go1.27

package goiter

// Transform returns an iterator that applies transformer to every value.
func (it Iterator[T]) Transform[U any](transformer func(T) U) Iterator[U] {
	return Transform(it, transformer)
}

// Transform2 returns a two-value iterator that applies transformer to every value.
func (it Iterator[T]) Transform2[U1, U2 any](transformer func(T) (U1, U2)) Iterator2[U1, U2] {
	return Transform12(it, transformer)
}

// FlatMap applies transformer to every value and yields all values from the returned iterators in order.
func (it Iterator[T]) FlatMap[TOutIter SeqX[U], U any](transformer func(T) TOutIter) Iterator[U] {
	return FlatMap(it, transformer)
}

// FlatMap2 applies transformer to every value and yields all pairs from the returned two-value iterators in order.
func (it Iterator[T]) FlatMap2[TOutIter Seq2X[U1, U2], U1, U2 any](transformer func(T) TOutIter) Iterator2[U1, U2] {
	return FlatMap12(it, transformer)
}

// Reduce folds the values yielded by it into a single accumulated value.
func (it Iterator[T]) Reduce[A any](init A, folder func(A, T) A) A {
	return Reduce(it, init, folder)
}

// Scan returns each intermediate accumulated value produced by folder.
func (it Iterator[T]) Scan[A any](init A, folder func(A, T) A) Iterator[A] {
	return Scan(it, init, folder)
}

// DistinctBy removes duplicate values according to the key returned by keySelector.
func (it Iterator[T]) DistinctBy[K comparable](keySelector func(T) K) Iterator[T] {
	return DistinctBy(it, keySelector)
}

// Zip pairs values from it and other until either iterator is exhausted.
func (it Iterator[T]) Zip[U any](other Iterator[U]) Iterator2[T, U] {
	return Zip(it, other)
}

// ZipAs pairs values from it and other and transforms each zipped pair into Out.
// If exhaust is true, iteration continues until both iterators are exhausted.
func (it Iterator[T]) ZipAs[U, Out any](
	other Iterator[U],
	transformer func(*Zipped[T, U]) Out,
	exhaust bool,
) Iterator[Out] {
	return ZipAs(it, other, transformer, exhaust)
}

// OfType returns only the values that can be asserted to U.
func (it Iterator[T]) OfType[U any]() Iterator[U] {
	return OfType[U](it)
}

// ToMapBy collects values yielded by it into a map keyed by the value returned from keySelector.
// If multiple values produce the same key, later values overwrite earlier ones.
func (it Iterator[T]) ToMapBy[K comparable](keySelector func(T) K) map[K]T {
	return ToMapBy(it, keySelector)
}
