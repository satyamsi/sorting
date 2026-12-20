// Package sorting implements a generic in-memory sort.
package sorting

import "cmp"

// Sort sorts s in place, in ascending order, using heapsort.
func Sort[T cmp.Ordered](s []T) {
	for i := len(s)/2 - 1; i >= 0; i-- {
		siftDown(s, i)
	}
	for end := len(s) - 1; end > 0; end-- {
		s[0], s[end] = s[end], s[0]
		siftDown(s[:end], 0)
	}
}

// siftDown restores the max-heap property for the subtree rooted at i.
func siftDown[T cmp.Ordered](s []T, i int) {
	for {
		child := 2*i + 1
		if child >= len(s) {
			return
		}
		if child+1 < len(s) && cmp.Less(s[child], s[child+1]) {
			child++
		}
		if !cmp.Less(s[i], s[child]) {
			return
		}
		s[i], s[child] = s[child], s[i]
		i = child
	}
}
