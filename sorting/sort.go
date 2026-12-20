// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// Sort sorts s in place, in ascending order, using bubble sort.
func Sort[T cmp.Ordered](s []T) {
	for end := len(s); end > 1; {
		last := 0
		for i := 1; i < end; i++ {
			if cmp.Less(s[i], s[i-1]) {
				s[i], s[i-1] = s[i-1], s[i]
				last = i
			}
		}
		end = last
	}
}
