package main

import (
	"bytes"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

// testMeasurement parses an exact ns/op, B/op and allocs/op fixture.
func testMeasurement(t *testing.T, text string) measurement {
	t.Helper()
	fields := strings.Fields(text)
	if len(fields) != 3 {
		t.Fatalf("expected three fixture metrics, got %q", text)
	}
	var values measurement
	for index, field := range fields {
		value, ok := new(big.Rat).SetString(field)
		if !ok {
			t.Fatalf("invalid fixture metric %q", field)
		}
		values[index] = value
	}
	return values
}

// TestComparisonLimits keeps time tolerance separate from strict allocation equality.
func TestComparisonLimits(t *testing.T) {
	cases := []struct {
		// name identifies the comparison boundary.
		name string
		// before provides the baseline's three metrics.
		before string
		// after provides the candidate's three metrics.
		after string
		// tolerance is the allowed time regression percentage.
		tolerance int
		// reason is empty for passing cases and identifies a required failure otherwise.
		reason string
	}{
		{name: "faster", before: "100 16 1", after: "97 16 1", tolerance: 3},
		{name: "one percent", before: "100 16 1", after: "101 16 1", tolerance: 3},
		{name: "three percent boundary", before: "100 16 1", after: "103 16 1", tolerance: 3},
		{name: "decimal boundary", before: "0.1 16 1", after: "0.103 16 1", tolerance: 3},
		{name: "regression", before: "100 16 1", after: "103.01 16 1", tolerance: 3, reason: "time regression"},
		{name: "stricter limit", before: "100 16 1", after: "102 16 1", tolerance: 1, reason: "time regression"},
		{name: "zero time", before: "0 0 0", after: "0 0 0", tolerance: 3},
		{name: "zero baseline", before: "0 0 0", after: "0.1 0 0", tolerance: 3, reason: "time regression"},
		{name: "more bytes", before: "100 16 1", after: "90 17 1", tolerance: 3, reason: "B/op changed"},
		{name: "fewer bytes", before: "100 16 1", after: "90 15 1", tolerance: 3, reason: "B/op changed"},
		{name: "more allocations", before: "100 16 1", after: "90 16 2", tolerance: 3, reason: "allocs/op changed"},
		{name: "fewer allocations", before: "100 16 1", after: "90 16 0", tolerance: 3, reason: "allocs/op changed"},
		{
			name:      "large byte counts remain exact",
			before:    "100 9007199254740992 1",
			after:     "100 9007199254740993 1",
			tolerance: 3,
			reason:    "B/op changed",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			baseline := map[string]measurement{"BenchmarkText": testMeasurement(t, tc.before)}
			candidate := map[string]measurement{"BenchmarkText": testMeasurement(t, tc.after)}
			_, failures := compare(baseline, candidate, tc.tolerance)
			if tc.reason == "" {
				if len(failures) != 0 {
					t.Fatalf("unexpected failures: %v", failures)
				}
				return
			}
			if len(failures) != 1 || !strings.Contains(failures[0], tc.reason) {
				t.Fatalf("got failures %v, want %q", failures, tc.reason)
			}
		})
	}
}

// TestCaseCoverage rejects removed cases while reporting newly added cases.
func TestCaseCoverage(t *testing.T) {
	value := testMeasurement(t, "100 0 0")
	baseline := map[string]measurement{"BenchmarkOld": value}
	candidate := map[string]measurement{"BenchmarkNew": value}
	report, failures := compare(baseline, candidate, 3)
	if len(failures) != 1 || !strings.Contains(failures[0], "BenchmarkOld") {
		t.Fatalf("got %v, want one missing-case failure", failures)
	}
	if !strings.Contains(report, "MISSING") || !strings.Contains(report, "NEW") {
		t.Fatalf("report omitted case coverage: %s", report)
	}
}

// TestParseResults verifies CPU suffixes, custom metrics and exact arithmetic means.
func TestParseResults(t *testing.T) {
	for _, samples := range []int{3, 6} {
		t.Run(strconv.Itoa(samples), func(t *testing.T) {
			text := "goos: linux\n" + strings.Repeat(
				"BenchmarkText-1 1000 100 ns/op 16 B/op 1 allocs/op\n"+
					"BenchmarkText-1 1000 900 ns/op 16 B/op 1 allocs/op\n"+
					"BenchmarkText-1 1000 102 ns/op 16 B/op 1 allocs/op 12 MB/s\n",
				samples/3,
			) + "PASS\n"
			results, err := parseResults(strings.NewReader(text), samples)
			if err != nil {
				t.Fatal(err)
			}
			want := testMeasurement(t, "1102/3 16 1")
			got, found := results["BenchmarkText"]
			if !found || len(results) != 1 {
				t.Fatalf("unexpected benchmark names: %v", results)
			}
			for index := range want {
				if got[index].Cmp(want[index]) != 0 {
					t.Fatalf("metric %d = %s, want %s", index, got[index], want[index])
				}
			}
		})
	}
	text := "BenchmarkText 1 0.1 ns/op 16 B/op 1 allocs/op\n" +
		"BenchmarkText 1 0.2 ns/op 17 B/op 2 allocs/op\n"
	results, err := parseResults(strings.NewReader(text), 2)
	if err != nil {
		t.Fatal(err)
	}
	want := testMeasurement(t, "0.15 16.5 1.5")
	for index, got := range results["BenchmarkText"] {
		if got.Cmp(want[index]) != 0 {
			t.Fatalf("two-sample mean %d = %s, want %s", index, got, want[index])
		}
	}
}

// TestParseResultsInvalid rejects malformed, nonfinite and incomplete measurements.
func TestParseResultsInvalid(t *testing.T) {
	valid := "BenchmarkText 1000 100 ns/op 0 B/op 0 allocs/op\n"
	for _, text := range []string{
		"PASS\n",
		valid,
		"BenchmarkText 1 10 ns/op\n",
		"BenchmarkText 1 10 ns/op 0 B/op 0\n",
		strings.Replace(valid, "1000", "0", 1),
		strings.Replace(valid, "1000", "unknown", 1),
		strings.Replace(valid, "100 ns/op", "NaN ns/op", 1),
		strings.Replace(valid, "100 ns/op", "Inf ns/op", 1),
		strings.Replace(valid, "100 ns/op", "-1 ns/op", 1),
		strings.Replace(valid, "B/op", "unknown", 1),
	} {
		if _, err := parseResults(strings.NewReader(text), 2); err == nil {
			t.Errorf("accepted invalid or incomplete results: %q", text)
		}
	}
	want := errors.New("read failure")
	if _, err := parseResults(iotest.ErrReader(want), 2); !errors.Is(err, want) {
		t.Fatalf("reader error lost its cause: %v", err)
	}
}

// TestRun checks command failure behavior and persistent summary reports.
func TestRun(t *testing.T) {
	root := t.TempDir()
	baseline := filepath.Join(root, "base.txt")
	candidate := filepath.Join(root, "head.txt")
	output := filepath.Join(root, "report.md")
	if err := os.WriteFile(baseline, []byte(strings.Repeat(
		"BenchmarkText 1000 100 ns/op 16 B/op 1 allocs/op\n", 2,
	)), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		// metrics provides the candidate measurement for each repeated sample.
		metrics string
		// fails records whether the command must return an error.
		fails bool
	}{
		{metrics: "103 ns/op 16 B/op 1 allocs/op"},
		{metrics: "104 ns/op 16 B/op 1 allocs/op", fails: true},
		{metrics: "100 ns/op 17 B/op 1 allocs/op", fails: true},
		{metrics: "NaN ns/op 16 B/op 1 allocs/op", fails: true},
	}
	for _, tc := range cases {
		t.Run(tc.metrics, func(t *testing.T) {
			text := strings.Repeat("BenchmarkText 1000 "+tc.metrics+"\n", 2)
			if err := os.WriteFile(candidate, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout bytes.Buffer
			err := run([]string{
				"-baseline", baseline, "-candidate", candidate, "-output", output,
			}, &stdout)
			if (err != nil) != tc.fails {
				t.Fatalf("run returned %v, want failure %v", err, tc.fails)
			}
			report, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(report, []byte("# Benchmark comparison")) || stdout.String() != string(report) {
				t.Fatal("command did not persist and print its comparison report")
			}
		})
	}
}

// TestRunInvalidOptions rejects unsupported limits before reading input files.
func TestRunInvalidOptions(t *testing.T) {
	for _, extra := range [][]string{
		{"-tolerance", "0"},
		{"-tolerance", "4"},
		{"-samples", "0"},
		{"unexpected"},
	} {
		args := append([]string{"-baseline", "base", "-candidate", "head", "-output", "report"}, extra...)
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("accepted invalid options: %v", args)
		}
	}
	if err := run([]string{}, &bytes.Buffer{}); err == nil {
		t.Fatal("accepted missing input paths")
	}
}
