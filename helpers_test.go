// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"testing"
)

const (
	plainRoot  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"`
	linkedRoot = `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 10 10"`
)

func given(body string) string {
	return linkedRoot + ">" + body + "</svg>"
}

func plain(body string) string {
	return closed(plainRoot, body)
}

func linked(body string) string {
	return closed(linkedRoot, body)
}

func closed(root, body string) string {
	if body == "" {
		return root + "/>"
	}
	return root + ">" + body + "</svg>"
}

func sanitize(t *testing.T, input string) (string, Report) {
	t.Helper()
	output, report, err := Sanitize([]byte(input))
	if err != nil {
		t.Fatalf("Sanitize refused the document: %v", err)
	}
	assertOnlyListedNames(t, output)
	return string(output), report
}

func sanitizeWith(t *testing.T, options Options, input string) (string, Report) {
	t.Helper()
	output, report, err := New(options).Sanitize([]byte(input))
	if err != nil {
		t.Fatalf("Sanitize refused the document: %v", err)
	}
	assertOnlyListedNamesWith(t, output, options)
	return string(output), report
}

func removed(report Report) []string {
	lines := []string{}
	for _, r := range report.Removals {
		lines = append(lines, fmt.Sprintf("%s %s: %s", r.Kind, r.Name, r.Reason))
	}
	return lines
}

func assertOnlyListedNames(t testing.TB, output []byte) {
	t.Helper()
	assertOnlyListedNamesWith(t, output, Options{})
}

func assertOnlyListedNamesWith(t testing.TB, output []byte, options Options) {
	t.Helper()
	decoder := xml.NewDecoder(bytes.NewReader(output))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("output is not well-formed: %v\n%s", err, output)
		}
		switch tk := token.(type) {
		case xml.StartElement:
			listed := allowedElements[tk.Name.Local] || options.AllowRasterImages && tk.Name.Local == "image"
			if tk.Name.Space != svgNamespace || !listed {
				t.Fatalf("output holds element %q in namespace %q\n%s", tk.Name.Local, tk.Name.Space, output)
			}
			for _, a := range tk.Attr {
				if problem := attributeProblem(tk.Name.Local, a, options); problem != "" {
					t.Fatalf("output holds %s on %q\n%s", problem, tk.Name.Local, output)
				}
			}
		case xml.Comment, xml.ProcInst, xml.Directive:
			t.Fatalf("output holds a %T\n%s", tk, output)
		}
	}
}

func attributeProblem(element string, a xml.Attr, options Options) string {
	space, local := a.Name.Space, a.Name.Local
	described := fmt.Sprintf("attribute %q in namespace %q with value %q", local, space, a.Value)
	switch {
	case space == "" && local == "xmlns":
		if a.Value != svgNamespace {
			return described
		}
		return ""
	case space == "xmlns":
		if local != "xlink" || a.Value != xlinkNamespace {
			return described
		}
		return ""
	case space == xlinkNamespace && local == "href" && element == "image":
		if !options.AllowRasterImages || !isCanonicalRaster(a.Value) {
			return described
		}
		return ""
	case space == xlinkNamespace && local == "href":
		if !strings.HasPrefix(a.Value, "#") || !validID(a.Value[1:]) {
			return described
		}
		return ""
	case space == xmlNamespace && local == "space":
		return ""
	case space != "":
		return described
	}
	kind, listed := attributeKinds[local]
	if !listed {
		return described
	}
	if kind == kindText {
		return ""
	}
	if strings.ContainsAny(a.Value, `\"'<>&;@{}`) && kind != kindFontFamily && kind != kindID {
		return described
	}
	rest := strings.ToLower(a.Value)
	for {
		start := strings.Index(rest, "url(")
		if start < 0 {
			return ""
		}
		rest = rest[start+len("url("):]
		end := strings.IndexByte(rest, ')')
		if end < 0 || !strings.HasPrefix(rest, "#") || !validID(rest[1:end]) {
			return described
		}
		rest = rest[end:]
	}
}

const logo = `<defs>` +
	`<linearGradient id="g" x1="0" y1="0" x2="1" y2="1" gradientUnits="objectBoundingBox">` +
	`<stop offset="0" stop-color="#E30613"/>` +
	`<stop offset="1" stop-color="rgb(0, 0, 0)" stop-opacity="0.5"/>` +
	`</linearGradient>` +
	`<clipPath id="c"><rect width="10" height="10" rx="2"/></clipPath>` +
	`<mask id="m"><rect width="10" height="10" fill="#fff"/></mask>` +
	`<filter id="f" x="-10%" y="-10%" width="120%" height="120%">` +
	`<feGaussianBlur in="SourceAlpha" stdDeviation="2" result="blur"/>` +
	`<feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge>` +
	`</filter>` +
	`<path id="p" d="M1 1L9 9"/>` +
	`</defs>` +
	`<title>Logo</title>` +
	`<g clip-path="url(#c)" transform="translate(1 2) rotate(-45, 5, 5)">` +
	`<circle cx="5" cy="5" r="4" fill="url(#g)" stroke="currentColor" stroke-width="0.5"/>` +
	`<rect width="10" height="10" mask="url(#m)" filter="url(#f)" fill-rule="evenodd"/>` +
	`<use xlink:href="#p" stroke="#000"/>` +
	`</g>`

const classExport = `<?xml version="1.0" encoding="utf-8"?>
<!-- Generator: a vector editor, SVG Export Plug-In  -->
<svg version="1.1" id="Layer_1" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" x="0px" y="0px"
	 viewBox="0 0 100 100" style="enable-background:new 0 0 100 100;" xml:space="preserve">
<style type="text/css">
	.st0{fill:#E30613;}
	.st1{fill:none;stroke:#1D1D1B;stroke-width:2;stroke-miterlimit:10;}
</style>
<circle class="st0" cx="50" cy="50" r="40"/>
<path class="st1" d="M10,10L90,90"/>
</svg>
`

const styleAttributeExport = `<svg xmlns:inkscape="http://www.inkscape.org/namespaces/inkscape" xmlns:sodipodi="http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd" xmlns="http://www.w3.org/2000/svg" width="10mm" height="10mm" viewBox="0 0 10 10" inkscape:version="1.3">
<sodipodi:namedview id="base" pagecolor="#ffffff"/>
<g inkscape:label="Layer 1" id="layer1"><rect style="fill:#ff0000;fill-opacity:1;stroke:none;stroke-width:0.26" width="5" height="5" x="1" y="1" id="rect1"/></g>
</svg>`

func samples() []string {
	all := []string{given(logo), classExport, styleAttributeExport}
	for _, payload := range payloads {
		all = append(all, given(payload.body+bystander))
	}
	for _, payload := range hostileDocuments {
		all = append(all, payload.document)
	}
	for _, c := range cascadeCases {
		all = append(all, given(c.body))
	}
	for _, c := range unfoldableCases {
		all = append(all, given(c.body))
	}
	for _, attempt := range bypassAttempts {
		if attempt.err == nil {
			all = append(all, attempt.document)
		}
	}
	return all
}
