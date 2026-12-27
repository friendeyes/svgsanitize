// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var withoutNamespace = Options{AcceptMissingNamespace: true}

func copied(body string) string {
	return `<svg viewBox="0 0 10 10">` + body + `</svg>`
}

func TestReadsSVGCopiedFromAnHTMLPage(t *testing.T) {
	input := `<svg viewBox="0 0 10 10" onload="alert(1)">` +
		`<script>alert(2)</script>` +
		`<foreignObject width="10" height="10"><body><iframe src="javascript:alert(3)"></iframe></body></foreignObject>` +
		`<defs><path id="p" d="M1 1L9 9"/></defs>` +
		`<rect width="1" height="1" onclick="alert(4)" style="fill:#008f8a"/>` +
		`<use xlink:href="#p" stroke="#000"/>` +
		`</svg>`
	output, report := sanitizeWith(t, withoutNamespace, input)
	want := linked(`<defs><path id="p" d="M1 1L9 9"/></defs>` +
		`<rect width="1" height="1" fill="#008f8a"/>` +
		`<use xlink:href="#p" stroke="#000"/>`)
	if output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	wantReport := []string{
		"attribute onload: not allowed",
		"element script: not allowed",
		"element foreignObject: not allowed",
		"attribute onclick: not allowed",
	}
	if got := removed(report); !slices.Equal(got, wantReport) {
		t.Errorf("report %q, want %q", got, wantReport)
	}
}

func TestRemovesKnownAttacksFromADocumentWithoutANamespace(t *testing.T) {
	for _, payload := range payloads {
		t.Run(payload.name, func(t *testing.T) {
			output, report := sanitizeWith(t, withoutNamespace, copied(payload.body+bystander))
			assertNoTrace(t, output)
			if report.Clean() {
				t.Errorf("nothing was reported for %s", payload.body)
			}
			if !strings.Contains(output, bystander) {
				t.Errorf("the rest of the drawing is gone: %s", output)
			}
			if !strings.HasPrefix(output, `<svg xmlns="http://www.w3.org/2000/svg"`) {
				t.Errorf("the output does not declare the SVG namespace: %s", output)
			}
		})
	}
}

var namespaceCases = []struct {
	name     string
	document string
	want     string
	report   []string
}{
	{
		"an element behind a prefix that was never declared is foreign",
		`<svg><svg:rect width="1"/><x:script>alert(1)</x:script><rect width="2"/></svg>`,
		only(`<rect width="2"/>`),
		[]string{"element rect: foreign namespace", "element script: foreign namespace"},
	},
	{
		"an element behind a prefix bound to SVG is read as SVG",
		`<svg xmlns:s="http://www.w3.org/2000/svg"><s:rect width="1"/><s:script>alert(1)</s:script></svg>`,
		only(`<rect width="1"/>`),
		[]string{"element script: not allowed"},
	},
	{
		"an element behind a prefix bound to XHTML is foreign",
		`<svg xmlns:h="http://www.w3.org/1999/xhtml"><h:script>alert(1)</h:script><h:img src="x" onerror="alert(1)"/><rect width="1"/></svg>`,
		only(`<rect width="1"/>`),
		[]string{"element script: foreign namespace", "element img: foreign namespace"},
	},
	{
		"elements with no namespace, the SVG namespace and another one side by side",
		`<svg>` +
			`<g xmlns="http://www.w3.org/2000/svg"><rect width="1"/><g xmlns=""><circle r="1"/></g></g>` +
			`<g xmlns="http://www.w3.org/1999/xhtml"><script>alert(1)</script><svg><rect width="2"/></svg></g>` +
			`<g xmlns=""><ellipse rx="1"/></g>` +
			`</svg>`,
		only(`<g><rect width="1"/><g><circle r="1"/></g></g><g><ellipse rx="1"/></g>`),
		[]string{"element g: foreign namespace"},
	},
	{
		"an empty default namespace on the root is no namespace",
		`<svg xmlns=""><rect width="1"/></svg>`,
		only(`<rect width="1"/>`),
		[]string{},
	},
	{
		"xlink:href is read without a declaration, href wins over it",
		`<svg><use xlink:href="#a"/><use xlink:href="#b" href="#a"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="#a"/><use xlink:href="#a"/></svg>`,
		[]string{},
	},
	{
		"xlink:href that points outside is left out",
		`<svg><use xlink:href="http://evil.example/a.svg#a"/><a xlink:href="javascript:alert(1)"><rect width="1"/></a></svg>`,
		only(`<use/><g><rect width="1"/></g>`),
		[]string{"attribute href: external reference", "attribute href: not allowed"},
	},
	{
		"the xlink prefix is accepted on href only",
		`<svg><use xlink:title="t" xlink:onload="alert(1)" xlink:HREF="#a" xlink:show="new"/></svg>`,
		only(`<use/>`),
		[]string{
			"attribute title: foreign namespace",
			"attribute onload: foreign namespace",
			"attribute HREF: foreign namespace",
			"attribute show: foreign namespace",
		},
	},
	{
		"any other prefix that was never declared is foreign",
		`<svg><rect x:onload="alert(1)" svg:width="1" xmlns:href="#a" width="1"/><use x:href="#a" XLINK:href="#b"/></svg>`,
		only(`<rect width="1"/><use/>`),
		[]string{
			"attribute onload: foreign namespace",
			"attribute width: foreign namespace",
			"attribute href: foreign namespace",
			"attribute href: foreign namespace",
		},
	},
	{
		"xlink bound to another namespace is foreign",
		`<svg xmlns:xlink="http://evil.example/"><use xlink:href="#a"/></svg>`,
		only(`<use/>`),
		[]string{"attribute href: foreign namespace"},
	},
	{
		"a prefix bound to the literal namespace xlink reads as the undeclared one",
		`<svg xmlns:z="xlink"><use z:href="#a"/><use z:href="http://evil.example/a.svg#a"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="#a"/><use/></svg>`,
		[]string{"attribute href: external reference"},
	},
	{
		"a style element with no namespace is folded",
		`<svg><style>.a{fill:red}@import url(http://evil.example/a.css);</style><rect class="a"/></svg>`,
		only(`<rect fill="red"/>`),
		[]string{"rule @import: unsupported style"},
	},
	{
		"a nested svg with a handler",
		`<svg><svg onload="alert(1)"><rect width="1"/></svg></svg>`,
		only(`<svg><rect width="1"/></svg>`),
		[]string{"attribute onload: not allowed"},
	},
}

func TestReadsNamespacesInADocumentWithoutOne(t *testing.T) {
	for _, c := range namespaceCases {
		t.Run(c.name, func(t *testing.T) {
			output, report := sanitizeWith(t, withoutNamespace, c.document)
			if output != c.want {
				t.Errorf("got\n%s\nwant\n%s", output, c.want)
			}
			if got := removed(report); !slices.Equal(got, c.report) {
				t.Errorf("report %q, want %q", got, c.report)
			}
		})
	}
}

func TestARootThatIsNotSVGIsStillRefused(t *testing.T) {
	documents := map[string]string{
		"empty input":                                 ``,
		"an HTML document":                            `<html xmlns="http://www.w3.org/1999/xhtml"><body/></html>`,
		"an HTML document with no namespace":          `<html><body><svg/></body></html>`,
		"svg in another namespace":                    `<svg xmlns="http://example.com/"/>`,
		"svg behind a prefix of another namespace":    `<x:svg xmlns:x="http://example.com/"/>`,
		"svg behind a prefix that was never declared": `<x:svg><rect/></x:svg>`,
		"svg behind an undeclared prefix named svg":   `<svg:svg><rect/></svg:svg>`,
		"an SVG element that is not the root":         `<g><rect/></g>`,
		"svg in upper case":                           `<SVG><rect/></SVG>`,
	}
	for name, document := range documents {
		t.Run(name, func(t *testing.T) {
			refuses(t, New(withoutNamespace), document, ErrNotSVG)
		})
	}
	malformed := map[string]string{
		"an attribute without quotes": `<svg><rect width=1 /></svg>`,
		"an HTML entity":              `<svg><text>a&nbsp;b</text></svg>`,
		"an element left open":        `<svg><g><rect></svg>`,
		"a second root":               `<svg/><svg/>`,
	}
	for name, document := range malformed {
		t.Run(name, func(t *testing.T) {
			refuses(t, New(withoutNamespace), document, ErrMalformed)
		})
	}
}

func TestARootWithoutANamespaceIsRefusedWithoutTheOption(t *testing.T) {
	for name, sanitizer := range map[string]*Sanitizer{
		"the zero options":        New(Options{}),
		"only the image option":   New(withImages),
		"the package-level one":   standard,
		"other limits, no option": New(Options{MaxElements: 5}),
	} {
		t.Run(name, func(t *testing.T) {
			refuses(t, sanitizer, copied(bystander), ErrNotSVG)
		})
	}
}

func TestTheNamespaceOptionChangesNothingForARootInTheSVGNamespace(t *testing.T) {
	documents := samples()
	for _, attempt := range bypassAttempts {
		documents = append(documents, attempt.document)
	}
	for _, document := range entityDocuments {
		documents = append(documents, document)
	}
	documents = append(documents,
		fanOut(5), chain(17), nested(64),
		bare(`<g xmlns=""><rect width="1"/></g><use xlink:href="#a"/>`),
		only(`<use xlink:href="#a"/><rect xlink:title="t" width="1"/><g xmlns=""><script>alert(1)</script></g>`),
		`<s:svg xmlns:s="http://www.w3.org/2000/svg"><rect width="1"/><s:rect width="2"/></s:svg>`,
		`<svg xmlns="http://example.com/"><rect/></svg>`,
	)
	lenient := New(withoutNamespace)
	for _, document := range documents {
		output, report, err := Sanitize([]byte(document))
		lenientOutput, lenientReport, lenientErr := lenient.Sanitize([]byte(document))
		sameError := err == nil && lenientErr == nil || err != nil && lenientErr != nil && err.Error() == lenientErr.Error()
		if !bytes.Equal(output, lenientOutput) || !reflect.DeepEqual(report, lenientReport) || !sameError {
			t.Errorf("the option changed the result\nwithout %s %v %v\nwith    %s %v %v\nfor     %s",
				output, removed(report), err, lenientOutput, removed(lenientReport), lenientErr, document)
		}
	}
	output, report := sanitizeWith(t, withoutNamespace, only(`<g xmlns=""><rect width="1"/></g><use xlink:href="#a"/>`))
	if want := only(`<use/>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if got, want := removed(report), []string{"element g: foreign namespace", "attribute href: foreign namespace"}; !slices.Equal(got, want) {
		t.Errorf("report %q, want %q", got, want)
	}
}

func laxSamples() []string {
	all := []string{
		copied(logo),
		copied(`<style>.a{fill:red}</style><rect class="a" width="1"/><use xlink:href="#a"/>`),
		`<svg xmlns:xlink="http://www.w3.org/1999/xlink">` + logo + `</svg>`,
	}
	for _, payload := range payloads {
		all = append(all, copied(payload.body+bystander))
	}
	for _, c := range namespaceCases {
		all = append(all, c.document)
	}
	return all
}

func TestTheOutputOfADocumentWithoutANamespaceIsAnOrdinaryOne(t *testing.T) {
	for _, sample := range laxSamples() {
		once, _ := sanitizeWith(t, withoutNamespace, sample)
		twice, report := sanitizeWith(t, withoutNamespace, once)
		if twice != once {
			t.Errorf("second pass changed the document\nfirst  %s\nsecond %s", once, twice)
		}
		if !report.Clean() {
			t.Errorf("second pass reported %v for\n%s", removed(report), once)
		}
		byDefault, report := sanitize(t, once)
		if byDefault != once {
			t.Errorf("the default sanitizer changed the document\nfirst  %s\nsecond %s", once, byDefault)
		}
		if !report.Clean() {
			t.Errorf("the default sanitizer reported %v for\n%s", removed(report), once)
		}
	}
}

func TestBothOptionsTogether(t *testing.T) {
	both := Options{AllowRasterImages: true, AcceptMissingNamespace: true}
	link := dataURI("image/png", pngOf(3, 2))
	input := `<svg><image width="3" height="2" xlink:href="` + link + `"/><image href="http://evil.example/a.png"/><script>alert(1)</script></svg>`
	output, report := sanitizeWith(t, both, input)
	want := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><image width="3" height="2" xlink:href="` + link + `"/></svg>`
	if output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	wantReport := []string{"element image: external reference", "element script: not allowed"}
	if got := removed(report); !slices.Equal(got, wantReport) {
		t.Errorf("report %q, want %q", got, wantReport)
	}
	again, second := sanitizeWith(t, both, output)
	if again != output || !second.Clean() {
		t.Errorf("second pass gave\n%s\nand reported %v", again, removed(second))
	}
	refuses(t, New(both), `<svg>`+picture(dataURI("image/png", pngHeader(50_000, 50_000)))+`</svg>`, ErrTooComplex)
	if _, _, err := New(both).Sanitize([]byte(`<x:svg/>`)); !errors.Is(err, ErrNotSVG) {
		t.Errorf("got %v, want ErrNotSVG", err)
	}
}
