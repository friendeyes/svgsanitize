// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"slices"
	"strings"
	"testing"
)

func rectIn(output string) string {
	start := strings.Index(output, "<rect")
	if start < 0 {
		return ""
	}
	end := strings.Index(output[start:], "/>")
	if end < 0 {
		return output[start:]
	}
	return output[start : start+end+len("/>")]
}

var cascadeCases = []struct {
	name string
	body string
	rect string
}{
	{"a later rule wins", `<style>.a{fill:red}.a{fill:blue}</style><rect class="a"/>`, `<rect fill="blue"/>`},
	{"a class beats an element name", `<style>.a{fill:red}rect{fill:blue}</style><rect class="a"/>`, `<rect fill="red"/>`},
	{"an id beats a class", `<style>#r{fill:green}.a{fill:red}</style><rect id="r" class="a"/>`, `<rect id="r" fill="green"/>`},
	{"an element name beats the universal selector", `<style>rect{fill:blue}*{fill:red}</style><rect/>`, `<rect fill="blue"/>`},
	{"a style attribute beats a rule", `<style>.a{fill:red}</style><rect class="a" style="fill:blue"/>`, `<rect fill="blue"/>`},
	{"an important rule beats a style attribute", `<style>.a{fill:red !important}</style><rect class="a" style="fill:blue"/>`, `<rect fill="red"/>`},
	{"an important style attribute beats an important rule", `<style>.a{fill:red!important}</style><rect class="a" style="fill:blue ! important"/>`, `<rect fill="blue"/>`},
	{"an important rule beats a later one", `<style>.a{fill:red!important}.a{fill:blue}</style><rect class="a"/>`, `<rect fill="red"/>`},
	{"an important rule beats a more specific one", `<style>rect{fill:red !important}#r{fill:blue}</style><rect id="r"/>`, `<rect id="r" fill="red"/>`},
	{"a rule beats a presentation attribute", `<style>rect{fill:red}</style><rect fill="blue"/>`, `<rect fill="red"/>`},
	{"a presentation attribute stays without CSS", `<rect fill="blue"/>`, `<rect fill="blue"/>`},
	{"rule order decides between classes, not class order", `<style>.b{fill:blue}.a{fill:red}</style><rect class="a b"/>`, `<rect fill="red"/>`},
	{"a comma list is read selector by selector", `<style>.a, .b{stroke:#000}</style><rect class="b"/>`, `<rect stroke="#000"/>`},
	{"a style element after the element still applies", `<rect class="a"/><style>.a{fill:red}</style>`, `<rect fill="red"/>`},
	{"repeated classes with Unicode whitespace", `<rect class="b&#x2003;a a"/><style>.a{fill:red}.b{stroke:blue}</style>`, `<rect fill="red" stroke="blue"/>`},
	{"comments and CDATA are read through", `<style><![CDATA[/* c */ .a { fill : red ; } ]]></style><rect class="a"/>`, `<rect fill="red"/>`},
	{"a folded value replaces the attribute where it stood", `<rect fill="blue" width="1" style="fill:red;stroke:#000"/>`, `<rect fill="red" width="1" stroke="#000"/>`},
	{"property names are read in any case", `<rect style="FILL:red"/>`, `<rect fill="red"/>`},
	{"var gives its fallback", `<rect style="fill:var(--logo-a,#0B1B20)"/>`, `<rect fill="#0B1B20"/>`},
	{"var in a rule gives its fallback", `<style>.a{stroke:var( --brand , rgb(0, 143, 138) )}</style><rect class="a"/>`, `<rect stroke="rgb(0, 143, 138)"/>`},
	{"var in an attribute gives its fallback", `<rect fill="var(--x, var(--y, url('#g')))"/>`, `<rect fill="url(#g)"/>`},
	{"new attributes come in alphabetical order", `<rect style="stroke-width:2;opacity:.5;fill:red"/>`, `<rect fill="red" opacity=".5" stroke-width="2"/>`},
}

func TestCascade(t *testing.T) {
	for _, c := range cascadeCases {
		t.Run(c.name, func(t *testing.T) {
			output, report := sanitize(t, given(c.body))
			if got := rectIn(output); got != c.rect {
				t.Errorf("got %s, want %s", got, c.rect)
			}
			if strings.Contains(output, "style") || strings.Contains(output, "class") {
				t.Errorf("output still holds CSS: %s", output)
			}
			if !report.Clean() {
				t.Errorf("report is not empty: %v", removed(report))
			}
		})
	}
}

var unfoldableCases = []struct {
	name   string
	body   string
	rect   string
	report []string
}{
	{
		"inline styles and unsafe attributes without a stylesheet",
		`<g style="stroke:blue"><circle fill="url(other.svg#p)"/><rect class="a" style="fill:red"/></g>`,
		`<rect fill="red"/>`,
		[]string{"attribute fill: external reference"},
	},
	{
		"an outside url loses to the next declaration",
		`<style>.a{fill:red}</style><rect class="a" style="fill:url(http://evil.example/x.svg#p)"/>`,
		`<rect fill="red"/>`,
		[]string{"declaration fill: external reference"},
	},
	{
		"an attribute selector that would leak a value",
		`<style>rect[width^="1"]{fill:url(http://evil.example/leak?1)}</style><rect width="1"/>`,
		`<rect width="1"/>`,
		[]string{"declaration fill: external reference", `rule rect[width^="1"]: unsupported style`},
	},
	{
		"an escape is not decoded",
		`<rect style="fill:u\72l(http://evil.example/)"/>`,
		`<rect/>`,
		[]string{"declaration fill: unsafe value"},
	},
	{
		"at-rules are left out",
		`<style>@import url(http://evil.example/a.css); @media print{.a{fill:red}} .a{fill:blue}</style><rect class="a"/>`,
		`<rect fill="blue"/>`,
		[]string{"rule @import: unsupported style", "rule @media: unsupported style"},
	},
	{
		"selectors beyond one class, id or name are left out",
		`<style>rect.a{fill:red} g rect{fill:red} .a:hover{fill:red} [x]{fill:red} .a{fill:blue}</style><rect class="a"/>`,
		`<rect fill="blue"/>`,
		[]string{
			"rule rect.a: unsupported style",
			"rule g rect: unsupported style",
			"rule .a:hover: unsupported style",
			"rule [x]: unsupported style",
		},
	},
	{
		"a property without a presentation attribute is left out",
		`<rect style="mix-blend-mode:multiply;fill:red;transform:rotate(45deg)"/>`,
		`<rect fill="red"/>`,
		[]string{"declaration mix-blend-mode: unsupported style", "declaration transform: unsupported style"},
	},
	{
		"custom properties are left out",
		`<rect style="--c:red;fill:var(--c)"/>`,
		`<rect/>`,
		[]string{"declaration --c: unsupported style", "declaration fill: unsafe value"},
	},
	{
		"the fallback of var is checked like any value",
		`<style>.a{fill:red}</style><rect class="a" style="fill:var(--x, url(http://evil.example/p.svg#p))"/>`,
		`<rect fill="red"/>`,
		[]string{"declaration fill: external reference"},
	},
	{
		"var with an empty fallback is left out",
		`<style>.a{fill:red}</style><rect class="a" style="fill:var(--x,)"/>`,
		`<rect fill="red"/>`,
		[]string{"declaration fill: unsupported style"},
	},
	{
		"a broken declaration does not take the others with it",
		`<rect style="fill:red;;;garbage;stroke:#000"/>`,
		`<rect fill="red" stroke="#000"/>`,
		[]string{"declaration garbage: unsupported style"},
	},
	{
		"an empty value loses to the next declaration",
		`<style>.a{fill:red}</style><rect class="a" style="fill:"/>`,
		`<rect fill="red"/>`,
		[]string{"declaration fill: unsupported style"},
	},
	{
		"a style element of another type or medium is left out whole",
		`<style type="text/less">.a{fill:red}</style><style media="print">.a{fill:red}</style><style type="TEXT/CSS" media="screen">.a{stroke:#000}</style><rect class="a"/>`,
		`<rect stroke="#000"/>`,
		[]string{"element style: unsupported style", "element style: unsupported style"},
	},
}

func TestLeavesOutCSSThatCannotBeFolded(t *testing.T) {
	for _, c := range unfoldableCases {
		t.Run(c.name, func(t *testing.T) {
			output, report := sanitize(t, given(c.body))
			if got := rectIn(output); got != c.rect {
				t.Errorf("got %s, want %s", got, c.rect)
			}
			if got := removed(report); !slices.Equal(got, c.report) {
				t.Errorf("report %q, want %q", got, c.report)
			}
		})
	}
}
