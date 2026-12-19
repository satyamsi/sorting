package sorting

import (
	"slices"
	"testing"
)

// Inputs are kept small on purpose: 10 distinct elements already need about
// 3.6 million shuffles on average.
func TestSort(t *testing.T) {
	tests := []struct {
		name     string
		in, want []int
	}{
		{"nil", nil, nil},
		{"single", []int{1}, []int{1}},
		{"already sorted", []int{1, 2, 3}, []int{1, 2, 3}},
		{"reversed", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"duplicates", []int{2, 1, 2, 1}, []int{1, 1, 2, 2}},
		{"negatives", []int{3, -1, 0, -7}, []int{-7, -1, 0, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Clone(tt.in)
			Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Sort(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSortStrings(t *testing.T) {
	got := []string{"pear", "apple", "fig"}
	Sort(got)
	if want := []string{"apple", "fig", "pear"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestSort50000Numbers uses 49,999 equal values and one smaller value at the
// end. A random shuffle sorts that with probability 1/50,000, so it takes about
// 50,000 shuffles. The running time is random, typically several seconds and
// sometimes 30 or more. With 50,000 distinct values it would take about 50,000!
// shuffles and never finish.
func TestSort50000Numbers(t *testing.T) {
	const n = 50000
	in := slices.Repeat([]int32{2}, n)
	in[n-1] = 1

	want := slices.Repeat([]int32{2}, n)
	want[0] = 1

	Sort(in)
	if !slices.Equal(in, want) {
		t.Errorf("Sort did not sort %d numbers: smallest value is at index %d, want 0", n, slices.Index(in, 1))
	}
}
