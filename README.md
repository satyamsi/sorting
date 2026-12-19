# sorting

A command-line `sort` that uses bogosort: shuffle the input until it happens
to be sorted. Expected time is O(n * n!), with no worst-case bound.

```sh
go build -o bin/sort ./cmd/sort

./bin/sort pear apple fig
./bin/sort -n 10 9 2
./bin/sort -n -- -3 5 1        # -- is needed when the first value is negative
printf '3\n1\n2\n' | ./bin/sort -n
```

Keep inputs to about 10 distinct values or fewer. The expected number of
shuffles is n!, so 10 values need about 3.6 million and 13 need about 6 billion.

Run it as `./bin/sort`; plain `sort` is your system's normal sort.

Tests: `go test ./...`
