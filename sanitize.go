// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

// Package svgsanitize rewrites an untrusted SVG document into one that is safe
// for every consumer, a browser or a server-side renderer alike.
//
// The output is written from what was parsed, against an allowlist. It holds
// no script, no event handler, no CSS and no reference outside itself.
package svgsanitize

import (
	"bytes"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Errors for a document that is refused whole. They come wrapped with detail:
// test for them with errors.Is.
var (
	ErrTooLarge   = errors.New("svgsanitize: input is larger than the limit")
	ErrMalformed  = errors.New("svgsanitize: input is not well-formed XML in UTF-8")
	ErrEntities   = errors.New("svgsanitize: input declares entities")
	ErrNotSVG     = errors.New("svgsanitize: root element is not svg in the SVG namespace")
	ErrTooComplex = errors.New("svgsanitize: document is over a limit")
)

// Options are the limits a Sanitizer enforces. A zero or negative field takes
// its default. A document over a limit is refused, never cut. The one limit
// that refuses nothing is MaxReportedRemovals, which shortens the report.
type Options struct {
	// MaxInputBytes is the longest input read. Default 1 MiB.
	MaxInputBytes int
	// MaxElements is the most elements, kept or dropped. Default 10 000.
	MaxElements int
	// MaxDepth is the deepest nesting of elements. Default 64.
	MaxDepth int
	// MaxAttributeBytes is the longest attribute value. Default 256 KiB.
	MaxAttributeBytes int
	// MaxSelectors is the most selectors across all style elements. Default 2 000.
	MaxSelectors int
	// MaxRenderedElements is the most elements a renderer would draw once every
	// reference inside the document is followed, inherited paint and markers
	// included. Default 100 000.
	MaxRenderedElements int
	// MaxReferenceDepth is the longest chain of references. Default 16.
	MaxReferenceDepth int
	// MaxReportedRemovals is the most removals a Report lists. The rest are
	// counted in Report.Omitted. Default 1 000.
	MaxReportedRemovals int
}

// Sanitizer sanitizes documents within its limits. It is safe for concurrent use.
type Sanitizer struct {
	limits Options
}

// New returns a Sanitizer with the given limits.
func New(options Options) *Sanitizer {
	return &Sanitizer{limits: Options{
		MaxInputBytes:       positiveOr(options.MaxInputBytes, 1<<20),
		MaxElements:         positiveOr(options.MaxElements, 10_000),
		MaxDepth:            positiveOr(options.MaxDepth, 64),
		MaxAttributeBytes:   positiveOr(options.MaxAttributeBytes, 256<<10),
		MaxSelectors:        positiveOr(options.MaxSelectors, 2_000),
		MaxRenderedElements: positiveOr(options.MaxRenderedElements, 100_000),
		MaxReferenceDepth:   positiveOr(options.MaxReferenceDepth, 16),
		MaxReportedRemovals: positiveOr(options.MaxReportedRemovals, 1_000),
	}}
}

var standard = New(Options{})

// Sanitize rewrites input with the default limits. It returns the new
// document and what was left out of it.
func Sanitize(input []byte) ([]byte, Report, error) {
	return standard.Sanitize(input)
}

// Check returns the report Sanitize would, without writing a document.
func Check(input []byte) (Report, error) {
	return standard.Check(input)
}

// Sanitize rewrites input. It returns the new document and what was left out
// of it. On an error there is no document and the report is empty.
func (s *Sanitizer) Sanitize(input []byte) ([]byte, Report, error) {
	if len(input) > s.limits.MaxInputBytes {
		return nil, Report{}, fmt.Errorf("%w of %d bytes", ErrTooLarge, s.limits.MaxInputBytes)
	}
	input = bytes.TrimPrefix(input, byteOrderMark)
	if !utf8.Valid(input) {
		return nil, Report{}, malformed("invalid UTF-8")
	}
	parsed, err := parse(input, s.limits)
	if err != nil {
		return nil, Report{}, err
	}
	styles, err := parsed.styleIndex(s.limits)
	if err != nil {
		return nil, Report{}, err
	}
	if err := parsed.fold(styles, s.limits.MaxInputBytes); err != nil {
		return nil, Report{}, err
	}
	if err := checkReferences(parsed.root, parsed.identify(), s.limits); err != nil {
		return nil, Report{}, err
	}
	output, err := render(parsed, s.limits.MaxInputBytes)
	if err != nil {
		return nil, Report{}, err
	}
	return output, parsed.report(), nil
}

// Check returns the report Sanitize would, and the same error, without
// returning a document.
func (s *Sanitizer) Check(input []byte) (Report, error) {
	_, report, err := s.Sanitize(input)
	return report, err
}

var byteOrderMark = []byte{0xEF, 0xBB, 0xBF}

func positiveOr(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func tooComplex(format string, arguments ...any) error {
	return fmt.Errorf("%w: %s", ErrTooComplex, fmt.Sprintf(format, arguments...))
}

func tooLong(limit int) error {
	return tooComplex("document longer than %d bytes once rewritten", limit)
}

func malformed(detail string) error {
	return fmt.Errorf("%w: %s", ErrMalformed, detail)
}
