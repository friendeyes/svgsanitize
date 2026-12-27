// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const bareRoot = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">`

func bare(body string) string {
	return bareRoot + body + `</svg>`
}

func paddedTo(length int) string {
	return bare(strings.Repeat(" ", length-len(bare(""))))
}

func nested(levels int) string {
	return bare(strings.Repeat("<g>", levels) + strings.Repeat("</g>", levels))
}

func classes(count int) string {
	names := make([]string, count)
	for i := range names {
		names[i] = fmt.Sprintf(".a%d", i)
	}
	return bare(`<style>` + strings.Join(names, ",") + `{fill:red}</style>`)
}

func fanOut(levels int) string {
	var body strings.Builder
	body.WriteString(`<g id="l0"><rect width="1" height="1"/></g>`)
	for level := 1; level <= levels; level++ {
		fmt.Fprintf(&body, `<g id="l%d">`, level)
		for i := 0; i < 10; i++ {
			fmt.Fprintf(&body, `<use xlink:href="#l%d"/>`, level-1)
		}
		body.WriteString(`</g>`)
	}
	return bare(body.String())
}

func chain(length int) string {
	var body strings.Builder
	body.WriteString(`<g id="c0"/>`)
	for i := 1; i <= length; i++ {
		fmt.Fprintf(&body, `<use id="c%d" xlink:href="#c%d"/>`, i, i-1)
	}
	return bare(body.String())
}

func TestRefusesADocumentOverALimit(t *testing.T) {
	cases := []struct {
		name     string
		accepted string
		refused  string
		err      error
	}{
		{"input bytes", paddedTo(1 << 20), paddedTo(1<<20 + 1), ErrTooLarge},
		{"elements", bare(strings.Repeat("<g/>", 9_999)), bare(strings.Repeat("<g/>", 10_000)), ErrTooComplex},
		{"depth", nested(63), nested(64), ErrTooComplex},
		{"attribute bytes", bare(`<path d="` + strings.Repeat("0", 256<<10) + `"/>`), bare(`<path d="` + strings.Repeat("0", 256<<10+1) + `"/>`), ErrTooComplex},
		{"selectors", classes(2_000), classes(2_001), ErrTooComplex},
		{"elements drawn through references", fanOut(4), fanOut(5), ErrTooComplex},
		{"reference chain", chain(16), chain(17), ErrTooComplex},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(c.accepted)); err != nil {
				t.Errorf("a document at the limit was refused: %v", err)
			}
			output, report, err := Sanitize([]byte(c.refused))
			if !errors.Is(err, c.err) {
				t.Errorf("a document over the limit gave %v, want %v", err, c.err)
			}
			if output != nil || !report.Clean() {
				t.Errorf("a refused document came back with %d bytes and report %v", len(output), removed(report))
			}
		})
	}
}

func TestRefusesADocumentThatGrowsPastTheInputLimit(t *testing.T) {
	document := bare(`<style>*{font-family:` + strings.Repeat("a", 100) + `}</style>` + strings.Repeat("<g/>", 50))
	small := New(Options{MaxInputBytes: 2_000})
	if len(document) > 2_000 {
		t.Fatalf("the document is %d bytes, the test needs it under the limit", len(document))
	}
	if _, _, err := small.Sanitize([]byte(document)); !errors.Is(err, ErrTooComplex) {
		t.Errorf("got %v, want ErrTooComplex", err)
	}
	if _, _, err := Sanitize([]byte(document)); err != nil {
		t.Errorf("the default limit refused it: %v", err)
	}
}

func TestRefusesAStyleValueOverTheAttributeLimit(t *testing.T) {
	document := bare(`<style>.a{font-family:` + strings.Repeat("a", 101) + `}</style>`)
	if _, _, err := New(Options{MaxAttributeBytes: 100}).Sanitize([]byte(document)); !errors.Is(err, ErrTooComplex) {
		t.Errorf("got %v, want ErrTooComplex", err)
	}
	if _, _, err := New(Options{MaxAttributeBytes: 101}).Sanitize([]byte(document)); err != nil {
		t.Errorf("a value at the limit was refused: %v", err)
	}
}

func TestRefusesAReferenceCycle(t *testing.T) {
	cycles := map[string]string{
		"an element that uses itself":         `<use id="u" xlink:href="#u"/>`,
		"a group that uses itself":            `<g id="a"><use xlink:href="#a"/></g>`,
		"two gradients that inherit in turn":  `<linearGradient id="a" xlink:href="#b"/><linearGradient id="b" xlink:href="#a"/>`,
		"a pattern painted with itself":       `<pattern id="p" width="1" height="1"><rect width="1" height="1" fill="url(#p)"/></pattern>`,
		"a mask masked by itself":             `<mask id="m"><rect width="1" height="1" mask="url(#m)"/></mask>`,
		"a cycle through a style rule":        `<style>.a{fill:url(#p)}</style><pattern id="p" width="1" height="1"><rect class="a" width="1" height="1"/></pattern>`,
		"a use of the group that contains it": `<g id="outer"><g><use href="#outer"/></g></g>`,
	}
	for name, body := range cycles {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(bare(body))); !errors.Is(err, ErrTooComplex) {
				t.Errorf("got %v, want ErrTooComplex", err)
			}
		})
	}
}

func TestRefusesWhatIsNotWellFormed(t *testing.T) {
	documents := map[string]string{
		"mismatched end tag":                `<svg xmlns="http://www.w3.org/2000/svg"><g></svg>`,
		"unclosed root":                     `<svg xmlns="http://www.w3.org/2000/svg">`,
		"invalid UTF-8":                     "<svg xmlns=\"http://www.w3.org/2000/svg\"><title>\xff</title></svg>",
		"another encoding":                  `<?xml version="1.0" encoding="ISO-8859-1"?><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"unknown entity":                    `<svg xmlns="http://www.w3.org/2000/svg"><text>&xxe;</text></svg>`,
		"HTML entity":                       `<svg xmlns="http://www.w3.org/2000/svg"><text>&nbsp;</text></svg>`,
		"duplicate attribute":               `<svg xmlns="http://www.w3.org/2000/svg" width="1" width="2"/>`,
		"second root":                       `<svg xmlns="http://www.w3.org/2000/svg"/><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"text after the root":               `<svg xmlns="http://www.w3.org/2000/svg"/>trailing`,
		"text before the root":              `leading<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"unquoted attribute":                `<svg xmlns="http://www.w3.org/2000/svg" width=1/>`,
		"DOCTYPE inside the root":           `<svg xmlns="http://www.w3.org/2000/svg"><!DOCTYPE svg></svg>`,
		"declaration that is not a DOCTYPE": `<!ELEMENT svg ANY><svg xmlns="http://www.w3.org/2000/svg"/>`,
	}
	for name, document := range documents {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(document)); !errors.Is(err, ErrMalformed) {
				t.Errorf("got %v, want ErrMalformed", err)
			}
		})
	}
}

func TestRefusesWhatIsNotSVG(t *testing.T) {
	documents := map[string]string{
		"empty input":                              ``,
		"only whitespace":                          " \n",
		"only a comment":                           `<!-- nothing -->`,
		"an HTML document":                         `<html xmlns="http://www.w3.org/1999/xhtml"><body/></html>`,
		"svg without a namespace":                  `<svg><rect width="1" height="1"/></svg>`,
		"svg in another namespace":                 `<svg xmlns="http://example.com/"/>`,
		"svg behind a prefix of another namespace": `<x:svg xmlns:x="http://example.com/"/>`,
		"an SVG element that is not the root":      `<g xmlns="http://www.w3.org/2000/svg"/>`,
	}
	for name, document := range documents {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(document)); !errors.Is(err, ErrNotSVG) {
				t.Errorf("got %v, want ErrNotSVG", err)
			}
		})
	}
}
