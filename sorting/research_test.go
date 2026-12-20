//go:build research

// Measurement harness for program.md. Run it with ./run.sh.
package sorting

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// medianMS calls f repeatedly for about budget, at least once, and returns the
// median duration in milliseconds.
func medianMS(budget time.Duration, f func()) float64 {
	var times []time.Duration
	for begin := time.Now(); len(times) == 0 || time.Since(begin) < budget; {
		start := time.Now()
		f()
		times = append(times, time.Since(start))
	}
	slices.Sort(times)
	return float64(times[len(times)/2]) / float64(time.Millisecond)
}

func TestResearchMetric(t *testing.T) {
	fmt.Printf("test_ms:     %.4f\n", medianMS(3*time.Second, func() { TestSort50000Numbers(t) }))

	// The same slice building and comparing as the test, without sorting.
	fmt.Printf("overhead_ms: %.4f\n", medianMS(time.Second, func() {
		in := slices.Repeat([]int32{2}, 50000)
		want := slices.Repeat([]int32{2}, 50000)
		if !slices.Equal(in, want) {
			t.Error("slices differ")
		}
	}))
}

func check[T cmp.Ordered](t *testing.T, in []T) {
	t.Helper()
	got, want := slices.Clone(in), slices.Clone(in)
	Sort(got)
	slices.Sort(want)
	// cmp.Compare treats NaNs as equal to each other, unlike ==.
	if !slices.EqualFunc(got, want, func(a, b T) bool { return cmp.Compare(a, b) == 0 }) {
		t.Fatalf("wrong order for %d values of type %T", len(in), in)
	}
}

func TestResearchCorrect(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for n := range 300 {
		for _, limit := range []int{2, 10, 1 << 30} {
			ints := make([]int, n)
			floats := make([]float64, n)
			strs := make([]string, n)
			for i := range n {
				ints[i] = rng.IntN(limit) - limit/2
				floats[i] = float64(ints[i]) / 4
				if rng.IntN(20) == 0 {
					floats[i] = math.NaN()
				}
				strs[i] = fmt.Sprint(ints[i])
			}
			check(t, ints)
			check(t, floats)
			check(t, strs)

			slices.Sort(ints)
			if n > 1 { // almost sorted
				i, j := rng.IntN(n), rng.IntN(n)
				ints[i], ints[j] = ints[j], ints[i]
			}
			check(t, ints)
			slices.Sort(ints)
			slices.Reverse(ints)
			check(t, ints)
		}
	}
}

func TestResearchRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	in := make([]int32, 50000)
	for i := range in {
		in[i] = int32(rng.Uint32())
	}
	check(t, in)
	got := make([]int32, len(in))
	fmt.Printf("random_ms:   %.4f\n", medianMS(time.Second, func() {
		copy(got, in)
		Sort(got)
	}))
}
