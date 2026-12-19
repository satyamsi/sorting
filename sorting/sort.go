// Package sorting implements a deliberately terrible sorting algorithm.
package sorting

import (
	"cmp"
	"math/rand/v2"
	"slices"
)

// Sort sorts s in place, in ascending order, using bogosort: shuffle the
// slice at random until it happens to be sorted.
//
// For n distinct elements it needs n! shuffles on average, so the expected
// running time is O(n * n!). There is no upper bound on the worst case.
func Sort[T cmp.Ordered](s []T) {
	for !slices.IsSorted(s) {
		rand.Shuffle(len(s), func(i, j int) {
			s[i], s[j] = s[j], s[i]
		})
	}
}
