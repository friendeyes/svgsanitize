// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var codeSpan = regexp.MustCompile("`([^`]+)`")

func readmeTable(t *testing.T, header string) [][]string {
	t.Helper()
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	inside := false
	for _, line := range strings.Split(string(readme), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			if inside {
				break
			}
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if inside {
			rows = append(rows, cells)
		}
		inside = inside || cells[0] == header
	}
	if len(rows) < 2 {
		t.Fatalf("the readme has no table that starts with %q", header)
	}
	return rows[1:]
}

func namesIn(cell string) []string {
	names := []string{}
	for _, match := range codeSpan.FindAllStringSubmatch(cell, -1) {
		names = append(names, match[1])
	}
	slices.Sort(names)
	return names
}

func assertSameNames(t *testing.T, what string, got, want []string) {
	t.Helper()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: the readme and allow.go differ\nreadme   %q\nallow.go %q", what, got, want)
	}
}

func TestTheReadmeListsEveryElementKept(t *testing.T) {
	var listed, allowed []string
	for _, row := range readmeTable(t, "Elements") {
		listed = append(listed, namesIn(row[1])...)
	}
	for name := range allowedElements {
		allowed = append(allowed, name)
	}
	assertSameNames(t, "elements", listed, allowed)
}

func TestTheReadmeListsEveryAttributeKeptWithItsKind(t *testing.T) {
	allowed := map[valueKind][]string{
		kindReference: {"href", linkAttribute},
		kindSpace:     {spaceAttribute},
	}
	for name, kind := range attributeKinds {
		allowed[kind] = append(allowed[kind], name)
	}
	var plainNames []string
	for _, row := range readmeTable(t, "Plain attributes") {
		plainNames = append(plainNames, namesIn(row[1])...)
	}
	assertSameNames(t, "plain attributes", plainNames, allowed[kindPlain])
	delete(allowed, kindPlain)

	for _, row := range readmeTable(t, "Attribute") {
		names := namesIn(row[0])
		if len(names) == 0 {
			continue
		}
		kind := kindOf(names[0])
		if names[0] == "href" {
			kind = kindReference
		}
		assertSameNames(t, row[0], names, allowed[kind])
		delete(allowed, kind)
	}
	for _, names := range allowed {
		t.Errorf("the readme does not list %q", names)
	}
}

func TestTheReadmeListsEveryElementThatKeepsALink(t *testing.T) {
	for _, row := range readmeTable(t, "Attribute") {
		if !slices.Contains(namesIn(row[0]), "href") {
			continue
		}
		var allowed []string
		for name := range linkElements {
			allowed = append(allowed, name)
		}
		listed := slices.DeleteFunc(namesIn(row[1]), func(name string) bool { return name == "#id" })
		assertSameNames(t, "elements that keep a link", listed, allowed)
		return
	}
	t.Error("the readme does not list href")
}

func TestACleanReportDoesNotMeanTheInputWasUnchanged(t *testing.T) {
	for _, body := range []string{
		`<style>*{fill:red}</style><path/>`,
		`<!-- note --><path/>`,
	} {
		input := given(body)
		output, report := sanitize(t, input)
		if !report.Clean() || strings.Contains(output, "style") || strings.Contains(output, "note") {
			t.Errorf("%s gave %s with report %v", input, output, removed(report))
		}
	}
}

func TestTheReadmeExamplesGiveWhatTheySay(t *testing.T) {
	for _, row := range readmeTable(t, "In the upload") {
		input, want := namesIn(row[0]), namesIn(row[1])
		if len(input) != 1 || len(want) > 1 {
			t.Fatalf("row %q does not hold one input and at most one output", row)
		}
		output, _ := sanitize(t, given(input[0]))
		body := strings.Join(want, "")
		if output != plain(body) && output != linked(body) {
			t.Errorf("%s\ngot  %s\nwant %s", input[0], output, plain(body))
		}
	}
}
