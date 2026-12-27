// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize_test

import (
	"errors"
	"fmt"

	"github.com/friendeyes/svgsanitize"
)

func ExampleSanitize() {
	upload := []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)">` +
		`<script>alert(2)</script>` +
		`<circle r="4" style="fill: #008f8a"/>` +
		`</svg>`)

	output, report, err := svgsanitize.Sanitize(upload)
	if err != nil {
		fmt.Println("refused:", err)
		return
	}
	fmt.Println(string(output))
	for _, removal := range report.Removals {
		fmt.Printf("%s %s: %s\n", removal.Kind, removal.Name, removal.Reason)
	}
	// Output:
	// <svg xmlns="http://www.w3.org/2000/svg"><circle r="4" fill="#008f8a"/></svg>
	// attribute onload: not allowed
	// element script: not allowed
}

func ExampleCheck() {
	uploads := []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><circle r="4"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><circle r="4" onclick="alert(1)"/></svg>`,
	}
	for _, upload := range uploads {
		report, err := svgsanitize.Check([]byte(upload))
		fmt.Println(err == nil && report.Clean())
	}
	// Output:
	// true
	// false
}

func ExampleNew() {
	sanitizer := svgsanitize.New(svgsanitize.Options{MaxElements: 2})

	_, _, err := sanitizer.Sanitize([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><g><rect/></g></svg>`))
	fmt.Println(err)
	// Output:
	// svgsanitize: document is over a limit: more than 2 elements
}

func ExampleOptions() {
	copied := []byte(`<svg viewBox="0 0 10 10"><circle r="4" onclick="alert(1)"/></svg>`)

	_, _, err := svgsanitize.Sanitize(copied)
	fmt.Println(err)

	lenient := svgsanitize.New(svgsanitize.Options{AcceptMissingNamespace: true})
	output, _, err := lenient.Sanitize(copied)
	fmt.Println(string(output), err)
	// Output:
	// svgsanitize: root element is not svg in the SVG namespace
	// <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle r="4"/></svg> <nil>
}

func ExampleSanitize_errors() {
	uploads := []string{
		`<html xmlns="http://www.w3.org/1999/xhtml"/>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><g></svg>`,
		`<!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg"/>`,
	}
	for _, upload := range uploads {
		_, _, err := svgsanitize.Sanitize([]byte(upload))
		switch {
		case errors.Is(err, svgsanitize.ErrNotSVG):
			fmt.Println("not an SVG")
		case errors.Is(err, svgsanitize.ErrMalformed):
			fmt.Println("not well-formed")
		case errors.Is(err, svgsanitize.ErrEntities):
			fmt.Println("declares entities")
		}
	}
	// Output:
	// not an SVG
	// not well-formed
	// declares entities
}
