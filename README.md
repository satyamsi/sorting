# sorting

![Time of TestSort50000Numbers across 20 runs, falling from 12,764 ms with bogosort to 0.033 ms with the final hybrid sort](progress.png)

A command-line `sort` with its own sorting algorithm, written without Go's
`sort` or `slices.Sort`. If only a few values are out of place, it moves them
with binary insertion in O(n) time. Otherwise it uses merge sort, which takes
O(n log n) time and a buffer half the size of the input.

```sh
go build -o bin/sort ./cmd/sort

./bin/sort pear apple fig
./bin/sort -n 10 9 2
./bin/sort -n -- -3 5 1        # -- is needed when the first value is negative
printf '3\n1\n2\n' | ./bin/sort -n
```

Run it as `./bin/sort`; plain `sort` is your system's normal sort.

Tests: `go test ./...`

The algorithm was chosen by timing alternatives, starting from bogosort.
[program.md](program.md) describes the process, and `./run.sh` measures the
current version. `plot_progress.py` redraws the graph from
`results.tsv`, the local experiment log; it needs matplotlib.
