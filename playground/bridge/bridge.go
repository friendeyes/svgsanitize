// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

// Package bridge turns one call of the library into the plain value the
// playground page shows.
package bridge

import (
	"errors"
	"strings"

	"github.com/friendeyes/svgsanitize"
)

// Removal is one row of the report table.
type Removal struct {
	Kind   string
	Name   string
	Reason string
	Line   int
	Column int
}

// Result is what the page shows for one input: an output with what was left
// out, or the error the document was refused with. Adjustable says that another
// value in the library's Options could accept the refused document.
type Result struct {
	Output     string
	Refused    string
	Adjustable bool
	Removals   []Removal
	Omitted    int
}

// Options are the two switches of the page.
type Options struct {
	AllowRasterImages      bool
	AcceptMissingNamespace bool
}

// Run sanitizes input with the default limits and the given switches.
func Run(input []byte, options Options) Result {
	sanitizer := svgsanitize.New(svgsanitize.Options{
		AllowRasterImages:      options.AllowRasterImages,
		AcceptMissingNamespace: options.AcceptMissingNamespace,
	})
	output, report, err := sanitizer.Sanitize(input)
	if err != nil {
		return Result{Refused: err.Error(), Adjustable: isAdjustable(err)}
	}
	removals := make([]Removal, len(report.Removals))
	for i, r := range report.Removals {
		removals[i] = Removal{
			Kind:   string(r.Kind),
			Name:   r.Name,
			Reason: string(r.Reason),
			Line:   r.Line,
			Column: r.Column,
		}
	}
	return Result{Output: string(output), Removals: removals, Omitted: report.Omitted}
}

// The library gives a cycle the same error as a limit, and no option accepts it.
func isAdjustable(err error) bool {
	if errors.Is(err, svgsanitize.ErrTooLarge) {
		return true
	}
	return errors.Is(err, svgsanitize.ErrTooComplex) && !strings.HasSuffix(err.Error(), "an element refers to itself")
}
