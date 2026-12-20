# autoresearch: sorting

This is an experiment to have the LLM do its own research: find the sorting
algorithm that runs `TestSort50000Numbers` fastest.

## Setup

To set up a new experiment run:

1. **Pick a run tag** based on today's date (e.g. `dec19`). The branch `autoresearch/<tag>` must not already exist: this is a fresh run.
2. **Create the branch**: `git checkout -b autoresearch/<tag>` from current main.
3. **Read the in-scope files**:
   - `README.md`: repository context.
   - `sorting/sort_test.go`: the tests, including the one being timed. Do not modify.
   - `sorting/research_test.go` and `run.sh`: the measurement harness. Do not modify during a run.
   - `sorting/sort.go`: the file you modify.
4. **Initialize results.tsv** with just the header row. The baseline is recorded after the first run.
5. **Go**: start the experiment loop.

## Experimentation

Each experiment has a **hard limit of 60 seconds** for all test execution (compilation excluded). You launch it simply as: `./run.sh`.

**What you CAN do:**
- Modify `sorting/sort.go`. This is the only file you edit. Try any sorting algorithm, hybrid or low-level optimization.

**What you CANNOT do:**
- Modify `sorting/sort_test.go` or `go.mod`.
- Add dependencies, or call a ready-made sort (`sort.*`, `slices.Sort*`). The algorithm must be implemented natively in `sort.go`.
- Change the signature `func Sort[T cmp.Ordered](s []T)`.
- Special-case the benchmark input (its length, values or type). `Sort` must be a correct general-purpose sort.

**The goal is simple: get the lowest test_ms**, the time taken to run `TestSort50000Numbers`, while **all tests continue to pass**. A faster result with any failing test is a failure.

**random_ms** is the time to sort 50,000 random numbers. It does not decide what is kept, but it is logged because the timed test's input is almost sorted already: an algorithm can be very fast there and slow on ordinary data.

**Simplicity criterion**: All else being equal, simpler is better. A tiny gain that adds ugly complexity is not worth it. Equal speed with much simpler code is worth keeping.

**Noise**: Treat a difference under 3% as equal. Do not run anything else while measuring.

**The first run**: Your very first run should always be to establish the baseline, with `sort.go` as is.

## Output format

`run.sh` prints a summary like this (times in milliseconds):

```
test_ms:     12.3456
overhead_ms: 0.0456
random_ms:   4.5678
status:      pass
```

- `test_ms`: median time of the unmodified `TestSort50000Numbers`, called repeatedly for about 3 seconds. `go test` itself only reports to 10 ms.
- `overhead_ms`: the part of `test_ms` spent building and comparing slices in the test. No algorithm can go below it.
- `status`: `pass` only if every test passed within 60 seconds.

The bogosort baseline cannot sort random data in finite time, so run it as `./run.sh 'TestSort$|TestSortStrings|TestResearchMetric'`, which skips those checks. Never use this for any other experiment.

## Logging results

Log **every** experiment to `results.tsv`, including those slower than the current best (tab-separated, NOT comma-separated).

The TSV has a header row and 5 columns:

```
commit	test_ms	random_ms	status	description
```

1. git commit hash (short, 7 chars)
2. test_ms achieved; use 0.0000 for crashes
3. random_ms; use 0.0000 for crashes or if not measured
4. status: `keep`, `discard`, or `crash`
5. short text description of what this experiment tried

## The experiment loop

The experiment runs on a dedicated branch (e.g. `autoresearch/dec19`).

LOOP:

1. Look at the git state: the current branch/commit we're on
2. Change `sorting/sort.go` with an experimental idea
3. git commit
4. Run the experiment: `./run.sh > run.log 2>&1`
5. Read out the results: `grep "_ms:\|^status:" run.log`
6. If status is not `pass`, the run failed. Run `tail -n 50 run.log` and attempt a fix. If it doesn't work after a few attempts, give up.
7. Record the result in the tsv (NOTE: do not commit results.tsv, leave it untracked by git)
8. If test_ms improved (lower), you "advance" the branch: keep the commit and push it to GitHub with `git push -u origin autoresearch/<tag>`
9. If test_ms is equal or worse, git reset back to where you started. Never push a discarded commit

**Timeout**: A run that exceeds 60 seconds is stopped by `run.sh`. Treat it as a failure (log `crash`, revert).

**Crashes**: If it's something dumb and easy to fix (a typo, a missing import), fix it and re-run. If the idea itself is broken, log `crash` and move on.

**Autonomy**: Once the loop has begun, do NOT pause to ask the human if you should continue. If you run out of ideas, think harder: combine previous near-misses, try more radical changes. Stop only when the human interrupts you, or when `test_ms` is close to `overhead_ms` and several different ideas in a row bring no improvement beyond noise. Then report the results.
