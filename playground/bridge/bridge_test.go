// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package bridge

import (
	"strings"
	"testing"
)

const hostile = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" onload="alert(1)">
<script>alert(2)</script><circle r="4"/></svg>`

func TestGivesTheOutputAndWhatWasLeftOut(t *testing.T) {
	result := Run([]byte(hostile), Options{})

	if result.Refused != "" {
		t.Fatalf("refused: %s", result.Refused)
	}
	if strings.Contains(result.Output, "script") || strings.Contains(result.Output, "onload") {
		t.Fatalf("the output still holds the attack: %s", result.Output)
	}
	if !strings.Contains(result.Output, `<circle r="4"/>`) {
		t.Fatalf("the output lost the drawing: %s", result.Output)
	}
	want := []Removal{
		{Kind: "attribute", Name: "onload", Reason: "not allowed", Line: 1, Column: 1},
		{Kind: "element", Name: "script", Reason: "not allowed", Line: 2, Column: 1},
	}
	if len(result.Removals) != len(want) {
		t.Fatalf("removals = %+v, want %+v", result.Removals, want)
	}
	for i := range want {
		if result.Removals[i] != want[i] {
			t.Errorf("removal %d = %+v, want %+v", i, result.Removals[i], want[i])
		}
	}
}

func TestGivesTheErrorOfARefusedDocument(t *testing.T) {
	result := Run([]byte(`<html/>`), Options{})

	if result.Refused != "svgsanitize: root element is not svg in the SVG namespace" {
		t.Fatalf("refused = %q", result.Refused)
	}
	if result.Output != "" || len(result.Removals) != 0 {
		t.Fatalf("a refused document gave %+v", result)
	}
}

func TestTheSwitchesReachTheLibrary(t *testing.T) {
	copied := []byte(`<svg viewBox="0 0 10 10"><circle r="4"/></svg>`)

	if Run(copied, Options{}).Refused == "" {
		t.Fatal("a document with no namespace was accepted with the switch off")
	}
	accepted := Run(copied, Options{AcceptMissingNamespace: true})
	if accepted.Refused != "" || !strings.Contains(accepted.Output, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatalf("with the switch on: %+v", accepted)
	}

	picture := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGNgYGBgAAAABQABh6FO1AAAAABJRU5ErkJggg=="/></svg>`)
	if strings.Contains(Run(picture, Options{}).Output, "<image") {
		t.Fatal("an image was kept with the switch off")
	}
	if !strings.Contains(Run(picture, Options{AllowRasterImages: true}).Output, "<image") {
		t.Fatal("an image was left out with the switch on")
	}
}

func TestSaysWhichRefusalsAnOptionCanChange(t *testing.T) {
	document := func(body string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg">` + body + `</svg>`
	}
	cases := []struct {
		name       string
		input      string
		adjustable bool
	}{
		{"longer than the input limit", document(strings.Repeat(" ", 1<<20)), true},
		{"more elements than the limit", document(strings.Repeat("<g/>", 10_000)), true},
		{"an element that refers to itself", document(`<g id="a"><use href="#a"/></g>`), false},
		{"not SVG", `<html/>`, false},
		{"entities", `<!DOCTYPE svg [<!ENTITY a "b">]>` + document(""), false},
		{"not well-formed", `<svg`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := Run([]byte(c.input), Options{})
			if result.Refused == "" {
				t.Fatal("the document was not refused")
			}
			if result.Adjustable != c.adjustable {
				t.Errorf("adjustable = %v for %q", result.Adjustable, result.Refused)
			}
		})
	}
}
