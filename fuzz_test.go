// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func FuzzSanitize(f *testing.F) {
	fuzzWith(f, Options{})
}

func FuzzRasterImages(f *testing.F) {
	fuzzWith(f, Options{AllowRasterImages: true})
}

func FuzzMissingNamespace(f *testing.F) {
	fuzzWith(f, Options{AcceptMissingNamespace: true})
}

func FuzzBothOptions(f *testing.F) {
	fuzzWith(f, Options{AllowRasterImages: true, AcceptMissingNamespace: true})
}

func fuzzWith(f *testing.F, options Options) {
	for _, sample := range samples() {
		f.Add([]byte(sample))
	}
	for _, document := range entityDocuments {
		f.Add([]byte(document))
	}
	for _, sample := range rasterSamples() {
		f.Add([]byte(sample))
	}
	for _, sample := range laxSamples() {
		f.Add([]byte(sample))
	}
	f.Add([]byte(fanOut(5)))
	f.Add([]byte(chain(17)))
	f.Add([]byte(`<svg>` + picture(dataURI("image/png", pngHeader(100, 100))) + `<use xlink:href="#a"/></svg>`))
	sanitizer := New(options)
	f.Fuzz(func(t *testing.T, input []byte) {
		output, report, err := sanitizer.Sanitize(input)
		checked, checkErr := sanitizer.Check(input)
		if (err == nil) != (checkErr == nil) || !reflect.DeepEqual(checked, report) {
			t.Fatalf("Check gave %v, %v and Sanitize gave %v, %v", removed(checked), checkErr, removed(report), err)
		}
		if err != nil && (output != nil || !report.Clean()) {
			t.Fatalf("a refused document came back with %d bytes and report %v", len(output), removed(report))
		}
		assertSameAsWithoutOptions(t, options, input, output, report, err)
		if err != nil {
			return
		}
		assertOnlyListedNamesWith(t, output, options)
		assertUnchangedBy(t, sanitizer, output)
		if !options.AllowRasterImages {
			assertUnchangedBy(t, standard, output)
		}
	})
}

func assertUnchangedBy(t *testing.T, sanitizer *Sanitizer, output []byte) {
	t.Helper()
	again, second, err := sanitizer.Sanitize(output)
	if err != nil {
		t.Fatalf("the output was refused: %v\n%s", err, output)
	}
	if !bytes.Equal(again, output) {
		t.Fatalf("second pass changed the document\nfirst  %s\nsecond %s", output, again)
	}
	if !second.Clean() {
		t.Fatalf("second pass reported %v for\n%s", removed(second), output)
	}
}

func optionsConcern(options Options, report Report, err error) bool {
	if options.AcceptMissingNamespace && errors.Is(err, ErrNotSVG) {
		return true
	}
	if !options.AllowRasterImages {
		return false
	}
	if err != nil || report.Omitted > 0 {
		return true
	}
	for _, removal := range report.Removals {
		if removal.Kind == KindElement && removal.Name == rasterElement {
			return true
		}
	}
	return false
}

func assertSameAsWithoutOptions(t *testing.T, options Options, input, output []byte, report Report, err error) {
	t.Helper()
	plainOutput, plainReport, plainErr := Sanitize(input)
	if optionsConcern(options, plainReport, plainErr) {
		return
	}
	sameError := err == nil && plainErr == nil || err != nil && plainErr != nil && err.Error() == plainErr.Error()
	if !bytes.Equal(output, plainOutput) || !reflect.DeepEqual(report, plainReport) || !sameError {
		t.Fatalf("the options changed a document they do not concern\nwithout %s %v %v\nwith    %s %v %v",
			plainOutput, removed(plainReport), plainErr, output, removed(report), err)
	}
}
