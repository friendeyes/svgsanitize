// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the expected results in testdata/exports again")

const (
	exportsFolder   = "testdata/exports"
	expectedDefault = ".want"
	expectedOptions = ".options.want"
)

var everyOption = Options{AllowRasterImages: true, AcceptMissingNamespace: true}

type exportResult struct {
	output  []byte
	summary []byte
}

func (r exportResult) equal(other exportResult) bool {
	return bytes.Equal(r.output, other.output) && bytes.Equal(r.summary, other.summary)
}

func exportResultOf(t *testing.T, options Options, document []byte) exportResult {
	t.Helper()
	sanitizer := New(options)
	output, report, err := sanitizer.Sanitize(document)
	var summary strings.Builder
	if err != nil {
		fmt.Fprintf(&summary, "refused: %v\n", err)
		return exportResult{summary: []byte(summary.String())}
	}
	assertOnlyListedNamesWith(t, output, options)
	assertUnchangedBy(t, sanitizer, output)
	fmt.Fprintf(&summary, "left out: %d\n", len(report.Removals)+report.Omitted)
	for _, line := range removed(report) {
		summary.WriteString(line + "\n")
	}
	return exportResult{output: output, summary: []byte(summary.String())}
}

func exportInputs(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(exportsFolder, "*.svg"))
	if err != nil {
		t.Fatal(err)
	}
	inputs := []string{}
	for _, path := range paths {
		if !strings.HasSuffix(path, expectedDefault+".svg") {
			inputs = append(inputs, strings.TrimSuffix(path, ".svg"))
		}
	}
	if len(inputs) == 0 {
		t.Fatalf("no export in %s", exportsFolder)
	}
	return inputs
}

func readExpected(t *testing.T, base string) (exportResult, bool) {
	t.Helper()
	summary, err := os.ReadFile(base + ".txt")
	if errors.Is(err, fs.ErrNotExist) {
		return exportResult{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(base + ".svg")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return exportResult{output: output, summary: summary}, true
}

func writeExpected(t *testing.T, base string, result exportResult, keep bool) {
	t.Helper()
	for _, path := range []string{base + ".txt", base + ".svg"} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	if !keep {
		return
	}
	if err := os.WriteFile(base+".txt", result.summary, 0o644); err != nil {
		t.Fatal(err)
	}
	if result.output == nil {
		return
	}
	if err := os.WriteFile(base+".svg", result.output, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertExpected(t *testing.T, what string, got, want exportResult) {
	t.Helper()
	if !bytes.Equal(got.summary, want.summary) {
		t.Errorf("%s: what was left out changed\ngot\n%s\nwant\n%s", what, got.summary, want.summary)
	}
	if at, differs := firstDifference(got.output, want.output); differs {
		t.Errorf("%s: the output changed at byte %d\ngot  %q\nwant %q\nrun the test with -update and read the difference", what, at, excerpt(got.output, at), excerpt(want.output, at))
	}
}

func firstDifference(a, b []byte) (int, bool) {
	shorter := min(len(a), len(b))
	for i := range shorter {
		if a[i] != b[i] {
			return i, true
		}
	}
	return shorter, len(a) != len(b)
}

func excerpt(content []byte, at int) []byte {
	const around = 40
	return content[max(0, at-around):min(len(content), at+around)]
}

func TestGivesTheKnownResultForEveryExport(t *testing.T) {
	for _, input := range exportInputs(t) {
		t.Run(filepath.Base(input), func(t *testing.T) {
			document, err := os.ReadFile(input + ".svg")
			if err != nil {
				t.Fatal(err)
			}
			standard := exportResultOf(t, Options{}, document)
			lenient := exportResultOf(t, everyOption, document)

			if *update {
				writeExpected(t, input+expectedDefault, standard, true)
				writeExpected(t, input+expectedOptions, lenient, !lenient.equal(standard))
				return
			}

			wantStandard, found := readExpected(t, input+expectedDefault)
			if !found {
				t.Fatalf("no expected result beside %s.svg; run the test with -update and read what it wrote", input)
			}
			assertExpected(t, "with the default", standard, wantStandard)

			wantLenient, found := readExpected(t, input+expectedOptions)
			if !found {
				wantLenient = wantStandard
			} else if wantLenient.equal(wantStandard) {
				t.Errorf("%s%s repeats the default result; delete it", input, expectedOptions)
			}
			assertExpected(t, "with every option", lenient, wantLenient)
		})
	}
}
