// Command benchcmp compares median benchmark time and exact allocation metrics.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

// measurement holds read-only values ordered as ns/op, B/op and allocs/op.
type measurement [3]*big.Rat

// options configures the input files, sample requirements and regression limit.
type options struct {
	// baseline names the reference benchmark output file.
	baseline string
	// candidate names the proposed revision's benchmark output file.
	candidate string
	// output names the Markdown report file.
	output string
	// samples is the required number of observations per benchmark.
	samples int
	// tolerance is the maximum permitted median time regression, in percent.
	tolerance int
}

// main reports comparison failures and returns a nonzero process status.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run validates arguments, writes the report and rejects failed comparisons.
func run(args []string, out io.Writer) error {
	var opts options
	flags := flag.NewFlagSet("benchcmp", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.StringVar(
		&opts.baseline,
		"baseline",
		"",
		"reference benchmark output",
	)
	flags.StringVar(
		&opts.candidate,
		"candidate",
		"",
		"candidate benchmark output",
	)
	flags.StringVar(
		&opts.output,
		"output",
		"",
		"Markdown report destination",
	)
	flags.IntVar(
		&opts.samples,
		"samples",
		6,
		"required samples per benchmark",
	)
	flags.IntVar(
		&opts.tolerance,
		"tolerance",
		3,
		"maximum median time regression, from 1 to 3 percent",
	)
	if err := flags.Parse(args); err != nil {
		return err
	}
	missingInput := opts.baseline == "" || opts.candidate == ""
	if missingInput || opts.output == "" {
		return errors.New("baseline, candidate and output paths are required")
	}
	if flags.NArg() != 0 || opts.samples < 1 {
		return errors.New("unexpected positional arguments or nonpositive sample count")
	}
	if opts.tolerance < 1 || opts.tolerance > 3 {
		return errors.New("tolerance must be between 1 and 3 percent")
	}
	report, failures := comparisonReport(opts)
	if err := os.WriteFile(opts.output, []byte(report), 0o644); err != nil {
		return fmt.Errorf("write benchmark report: %w", err)
	}
	if _, err := io.WriteString(out, report); err != nil {
		return fmt.Errorf("print benchmark report: %w", err)
	}
	if len(failures) > 0 {
		return fmt.Errorf("benchmark comparison failed:\n%s", strings.Join(failures, "\n"))
	}
	return nil
}

// comparisonReport retains input failures in the report for the workflow summary.
func comparisonReport(opts options) (string, []string) {
	baseline, err := readResults(opts.baseline, opts.samples)
	if err != nil {
		return inputFailureReport(err)
	}
	candidate, err := readResults(opts.candidate, opts.samples)
	if err != nil {
		return inputFailureReport(err)
	}
	return compare(baseline, candidate, opts.tolerance)
}

// inputFailureReport preserves input diagnostics as a failed Markdown summary.
func inputFailureReport(err error) (string, []string) {
	return fmt.Sprintf("# Benchmark comparison\n\nInvalid benchmark input: %v\n", err), []string{err.Error()}
}

// readResults adds the input filename to parsing and filesystem diagnostics.
func readResults(path string, samples int) (map[string]measurement, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	// The input is read-only; closing it cannot change the parsed measurements.
	defer func() { _ = file.Close() }()
	results, err := parseResults(file, samples)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	return results, nil
}

// parseResults requires complete sample sets and returns their exact medians.
func parseResults(input io.Reader, samples int) (map[string]measurement, error) {
	observations := make(map[string][]measurement)
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		name, values, err := parseMeasurement(line)
		if err != nil {
			return nil, err
		}
		observations[name] = append(observations[name], values)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan benchmark output: %w", err)
	}
	if len(observations) == 0 {
		return nil, errors.New("no benchmark results")
	}
	results := make(map[string]measurement, len(observations))
	for name, values := range observations {
		if len(values) != samples {
			return nil, fmt.Errorf("%s has %d samples, expected %d", name, len(values), samples)
		}
		var medians measurement
		for index := range medians {
			column := make([]*big.Rat, len(values))
			for sample, value := range values {
				column[sample] = value[index]
			}
			medians[index] = median(column)
		}
		results[name] = medians
	}
	return results, nil
}

// parseMeasurement accepts Go benchmark rows and removes their optional CPU suffix.
func parseMeasurement(line string) (string, measurement, error) {
	fields := strings.Fields(line)
	if len(fields) < 8 || len(fields)%2 != 0 {
		return "", measurement{}, fmt.Errorf("malformed benchmark row: %s", line)
	}
	iterations, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil || iterations == 0 {
		return "", measurement{}, fmt.Errorf("invalid benchmark iteration count: %s", line)
	}
	metrics := make(map[string]string)
	for index := 2; index < len(fields); index += 2 {
		metrics[fields[index+1]] = fields[index]
	}
	var values measurement
	for index, unit := range []string{"ns/op", "B/op", "allocs/op"} {
		value, ok := new(big.Rat).SetString(metrics[unit])
		if !ok || value.Sign() < 0 {
			return "", measurement{}, fmt.Errorf("missing or invalid %s: %s", unit, line)
		}
		values[index] = value
	}
	name := fields[0]
	if dash := strings.LastIndexByte(name, '-'); dash >= 0 {
		if _, err := strconv.ParseUint(name[dash+1:], 10, 64); err == nil {
			name = name[:dash]
		}
	}
	return name, values, nil
}

// median returns a new rational value without rounding even-sized sample sets.
func median(values []*big.Rat) *big.Rat {
	slices.SortFunc(values, func(a, b *big.Rat) int { return a.Cmp(b) })
	middle := len(values) / 2
	if len(values)%2 != 0 {
		return new(big.Rat).Set(values[middle])
	}
	sum := new(big.Rat).Add(values[middle-1], values[middle])
	return sum.Quo(sum, big.NewRat(2, 1))
}

// compare reports removed cases, time regressions and any change to allocation medians.
func compare(baseline, candidate map[string]measurement, tolerance int) (string, []string) {
	names := make(map[string]struct{}, len(baseline)+len(candidate))
	for _, results := range []map[string]measurement{baseline, candidate} {
		for name := range results {
			names[name] = struct{}{}
		}
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	slices.Sort(ordered)
	var report strings.Builder
	fmt.Fprintf(&report, "# Benchmark comparison\n\nMedian time regression allowance: %d%%. ", tolerance)
	report.WriteString("Allocation medians must match exactly.\n\n")
	report.WriteString("| Benchmark | ns/op (base → candidate) | Time change | B/op | allocs/op | Result |\n")
	report.WriteString("| --- | ---: | ---: | ---: | ---: | --- |\n")
	failures := []string{}
	for _, name := range ordered {
		before, hadBaseline := baseline[name]
		after, hasCandidate := candidate[name]
		if !hasCandidate {
			failures = append(failures, name+": baseline benchmark is missing from candidate")
			fmt.Fprintf(&report, "| `%s` | — | — | — | — | MISSING |\n", name)
			continue
		}
		if !hadBaseline {
			fmt.Fprintf(
				&report,
				"| `%s` | new: %s | — | %s | %s | NEW |\n",
				name,
				metricText(after[0]),
				metricText(after[1]),
				metricText(after[2]),
			)
			continue
		}
		problems := comparisonFailures(before, after, tolerance)
		result := "PASS"
		if len(problems) > 0 {
			result = strings.Join(problems, ", ")
			failures = append(failures, name+": "+result)
		}
		fmt.Fprintf(
			&report,
			"| `%s` | %s → %s | %s | %s → %s | %s → %s | %s |\n",
			name,
			metricText(before[0]),
			metricText(after[0]),
			timeChange(before[0], after[0]),
			metricText(before[1]),
			metricText(after[1]),
			metricText(before[2]),
			metricText(after[2]),
			result,
		)
	}
	fmt.Fprintf(&report, "\n%d benchmark case(s) failed.\n", len(failures))
	return report.String(), failures
}

// comparisonFailures evaluates exact limits independently of report rounding.
func comparisonFailures(before, after measurement, tolerance int) []string {
	problems := []string{}
	limit := new(big.Rat).Mul(before[0], big.NewRat(int64(100+tolerance), 100))
	if after[0].Cmp(limit) > 0 {
		problems = append(problems, "time regression")
	}
	for index, unit := range []string{"B/op", "allocs/op"} {
		if before[index+1].Cmp(after[index+1]) != 0 {
			problems = append(problems, unit+" changed")
		}
	}
	return problems
}

// metricText formats exact medians for display without changing comparison values.
func metricText(value *big.Rat) string {
	return strings.TrimRight(strings.TrimRight(value.FloatString(6), "0"), ".")
}

// timeChange returns a signed percentage or n/a for a zero baseline.
func timeChange(before, after *big.Rat) string {
	if before.Sign() == 0 {
		return "n/a"
	}
	ratio := new(big.Rat).Sub(after, before)
	ratio.Quo(ratio, before).Mul(ratio, big.NewRat(100, 1))
	prefix := "+"
	if ratio.Sign() < 0 {
		prefix = ""
	}
	return prefix + ratio.FloatString(2) + "%"
}
