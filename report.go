// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

// Kind says what a Removal left out.
type Kind string

const (
	KindElement     Kind = "element"
	KindAttribute   Kind = "attribute"
	KindText        Kind = "text"
	KindDeclaration Kind = "declaration"
	KindRule        Kind = "rule"
	KindInstruction Kind = "instruction"
	KindDoctype     Kind = "doctype"
)

// Reason says why a Removal was left out.
type Reason string

const (
	ReasonNotAllowed        Reason = "not allowed"
	ReasonForeignNamespace  Reason = "foreign namespace"
	ReasonExternalReference Reason = "external reference"
	ReasonUnsafeValue       Reason = "unsafe value"
	ReasonUnsupportedStyle  Reason = "unsupported style"
	ReasonDuplicateID       Reason = "duplicate id"
)

// Removal is one thing the input held that the output does not.
// Line and Column locate the element it belongs to, 1-based, Column in bytes.
// Name is text from the input: escape it before showing it.
type Removal struct {
	Kind   Kind
	Name   string
	Reason Reason
	Line   int
	Column int
}

// Report lists what was left out, in document order.
type Report struct {
	// Removals holds at most Options.MaxReportedRemovals entries.
	Removals []Removal
	// Omitted counts what was left out past that and is not listed.
	Omitted int
}

// Clean reports whether nothing was reported as left out. It does not say that
// the input is safe to store as it came: comments and folded CSS are not
// reported. Store the output of Sanitize, never the input.
func (r Report) Clean() bool {
	return len(r.Removals) == 0
}

const labelBytes = 64

func label(name string) string {
	if len(name) <= labelBytes {
		return name
	}
	cut := labelBytes
	for cut > 0 && !utf8.RuneStart(name[cut]) {
		cut--
	}
	return name[:cut]
}

func (d *document) drop(kind Kind, name string, reason Reason, at position) {
	if len(d.removals) >= d.maxRemovals {
		d.omitted++
		return
	}
	d.removals = append(d.removals, Removal{
		Kind:   kind,
		Name:   label(name),
		Reason: reason,
		Line:   at.line,
		Column: at.column,
	})
}

func (d *document) report() Report {
	slices.SortStableFunc(d.removals, func(a, b Removal) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	return Report{Removals: d.removals, Omitted: d.omitted}
}
