// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// Sort sorts s in place, in ascending order, using binary insertion sort.
func Sort[T cmp.Ordered](s []T) {
	for i := firstUnsorted(s, 1); i < len(s); i = firstUnsorted(s, i+1) {
		insert(s, i)
	}
}

// firstUnsorted returns the first index i >= from where s[i-1] <= s[i] does not
// hold, or len(s) if there is none. It also stops at NaNs, which insert handles.
func firstUnsorted[T cmp.Ordered](s []T, from int) int {
	if from >= len(s) {
		return len(s)
	}
	prev := s[from-1]
	for i, v := range s[from:] {
		if !(prev <= v) {
			return from + i
		}
		prev = v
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
