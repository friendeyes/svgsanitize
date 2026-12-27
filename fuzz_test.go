// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"reflect"
	"testing"
)

func FuzzSanitize(f *testing.F) {
	for _, sample := range samples() {
		f.Add([]byte(sample))
	}
	for _, document := range entityDocuments {
		f.Add([]byte(document))
	}
	f.Add([]byte(fanOut(5)))
	f.Add([]byte(chain(17)))
	f.Fuzz(func(t *testing.T, input []byte) {
		output, report, err := Sanitize(input)
		checked, checkErr := Check(input)
		if (err == nil) != (checkErr == nil) || !reflect.DeepEqual(checked, report) {
			t.Fatalf("Check gave %v, %v and Sanitize gave %v, %v", removed(checked), checkErr, removed(report), err)
		}
		if err != nil {
			if output != nil || !report.Clean() {
				t.Fatalf("a refused document came back with %d bytes and report %v", len(output), removed(report))
			}
			return
		}
		assertOnlyListedNames(t, output)
		again, second, err := Sanitize(output)
		if err != nil {
			t.Fatalf("the output was refused: %v\n%s", err, output)
		}
		if !bytes.Equal(again, output) {
			t.Fatalf("second pass changed the document\nfirst  %s\nsecond %s", output, again)
		}
		if !second.Clean() {
			t.Fatalf("second pass reported %v for\n%s", removed(second), output)
		}
	})
}
