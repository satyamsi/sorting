// Command sort sorts its arguments, or lines from standard input, very slowly.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"

	"sorting/sorting"
)

func main() {
	numeric := flag.Bool("n", false, "compare values as numbers instead of text")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), "usage: sort [-n] [--] [value ...]\n\n"+
			"Sorts the values, or lines from standard input if none are given.\n"+
			"Uses bogosort: more than about 10 values may take practically forever.\n"+
			"Put -- before the values if the first one is negative.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if err := run(flag.Args(), *numeric, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sort:", err)
		os.Exit(1)
	}
}

func run(values []string, numeric bool, in io.Reader, out io.Writer) error {
	if len(values) == 0 {
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			values = append(values, scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			return err
		}
	}

	if numeric {
		if err := sortNumeric(values); err != nil {
			return err
		}
	} else {
		sorting.Sort(values)
	}

	for _, v := range values {
		if _, err := fmt.Fprintln(out, v); err != nil {
			return err
		}
	}
	return nil
}

// sortNumeric sorts values by their numeric value, keeping the original text
// of each one so that 500000 is not printed back as 1e+06.
func sortNumeric(values []string) error {
	numbers := make([]float64, len(values))
	texts := make(map[float64][]string)
	for i, v := range values {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(n) {
			return fmt.Errorf("invalid number %q", v)
		}
		numbers[i] = n
		texts[n] = append(texts[n], v)
	}

	sorting.Sort(numbers)
	for i, n := range numbers {
		values[i] = texts[n][0]
		texts[n] = texts[n][1:]
	}
	return nil
}
