// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// Sort sorts s in place, in ascending order, using binary insertion sort.
func Sort[T cmp.Ordered](s []T) {
	for i := 1; i < len(s); i++ {
		v := s[i]
		if !cmp.Less(v, s[i-1]) {
			continue
		}
		lo, hi := 0, i-1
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
}
