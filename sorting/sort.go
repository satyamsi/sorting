// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// maxInserts is how many out-of-place values Sort moves one by one before it
// decides that s is not almost sorted.
const maxInserts = 8

// Sort sorts s in ascending order. If only a few values are out of place it
// moves them with binary insertion, which takes O(n) time. Otherwise it uses
// merge sort, which takes O(n log n) time and a buffer half the size of s.
func Sort[T cmp.Ordered](s []T) {
	inserts := 0
	for i := firstUnsorted(s, 1); i < len(s); i = firstUnsorted(s, i+1) {
		if inserts == maxInserts {
			mergeSort(s, make([]T, len(s)/2))
			return
		}
		insert(s, i)
		inserts++
	}
}

// firstUnsorted returns the first index i >= from where s[i-1] <= s[i] does not
// hold, or len(s) if there is none. It also stops at NaNs, which insert handles.
func firstUnsorted[T cmp.Ordered](s []T, from int) int {
	// Check 8 neighbouring pairs per step, then finish one by one.
	for ; from+8 <= len(s); from += 8 {
		t := s[from-1:][:9]
		if !(t[0] <= t[1] &&
			t[1] <= t[2] &&
			t[2] <= t[3] &&
			t[3] <= t[4] &&
			t[4] <= t[5] &&
			t[5] <= t[6] &&
			t[6] <= t[7] &&
			t[7] <= t[8]) {
			break
		}
	}
	for ; from < len(s); from++ {
		if !(s[from-1] <= s[from]) {
			return from
		}
	}
	return len(s)
}

// insert moves s[i] to its place in the sorted slice s[:i].
func insert[T cmp.Ordered](s []T, i int) {
	v := s[i]
	lo, hi := 0, i
	for lo < hi {
		mid := (lo + hi) / 2
		if cmp.Less(v, s[mid]) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	copy(s[lo+1:i+1], s[lo:i])
	s[lo] = v
}

// mergeSort sorts s using buf, which must hold at least len(s)/2 values.
func mergeSort[T cmp.Ordered](s, buf []T) {
	if len(s) <= 12 {
		for i := 1; i < len(s); i++ {
			v, j := s[i], i
			for ; j > 0 && cmp.Less(v, s[j-1]); j-- {
				s[j] = s[j-1]
			}
			s[j] = v
		}
		return
	}
	mid := len(s) / 2
	mergeSort(s[:mid], buf)
	mergeSort(s[mid:], buf)
	if !cmp.Less(s[mid], s[mid-1]) {
		return // already in order
	}

	left := buf[:copy(buf, s[:mid])]
	i, j, k := 0, mid, 0
	for i < len(left) && j < len(s) {
		if cmp.Less(s[j], left[i]) {
			s[k] = s[j]
			j++
		} else {
			s[k] = left[i]
			i++
		}
		k++
	}
	copy(s[k:], left[i:])
}
