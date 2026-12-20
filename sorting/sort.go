// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// Sort sorts s in place, in ascending order, using three-way quicksort.
func Sort[T cmp.Ordered](s []T) {
	for len(s) > 1 {
		pivot := s[len(s)/2]
		lt, i, gt := 0, 0, len(s)
		for i < gt {
			switch {
			case s[i] == pivot:
				i++
			case cmp.Less(s[i], pivot):
				s[lt], s[i] = s[i], s[lt]
				lt++
				i++
			case cmp.Less(pivot, s[i]):
				gt--
				s[i], s[gt] = s[gt], s[i]
			default:
				i++
			}
		}
		// Recurse into the smaller side to keep the stack shallow.
		if lt < len(s)-gt {
			Sort(s[:lt])
			s = s[gt:]
		} else {
			Sort(s[gt:])
			s = s[:lt]
		}
	}
}
