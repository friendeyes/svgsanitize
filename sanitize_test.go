// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestKeepsALogoAsItIs(t *testing.T) {
	output, report := sanitize(t, given(logo))
	if want := linked(logo); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if !report.Clean() {
		t.Errorf("report is not empty: %v", removed(report))
	}
}

func TestFoldsClassRulesIntoAttributes(t *testing.T) {
	output, report := sanitize(t, classExport)
	want := `<svg xmlns="http://www.w3.org/2000/svg" version="1.1" id="Layer_1" x="0px" y="0px" viewBox="0 0 100 100" xml:space="preserve">` + "\n\n" +
		`<circle cx="50" cy="50" r="40" fill="#E30613"/>` + "\n" +
		`<path d="M10,10L90,90" fill="none" stroke="#1D1D1B" stroke-miterlimit="10" stroke-width="2"/>` + "\n" +
		`</svg>`
	if output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	wantReport := []Removal{{KindDeclaration, "enable-background", ReasonUnsupportedStyle, 3, 1}}
	if !reflect.DeepEqual(report.Removals, wantReport) {
		t.Errorf("report %+v, want %+v", report.Removals, wantReport)
	}
}

func TestFoldsStyleAttributesAndDropsEditorData(t *testing.T) {
	output, report := sanitize(t, styleAttributeExport)
	want := `<svg xmlns="http://www.w3.org/2000/svg" width="10mm" height="10mm" viewBox="0 0 10 10">` + "\n\n" +
		`<g id="layer1"><rect width="5" height="5" x="1" y="1" id="rect1" fill="#ff0000" fill-opacity="1" stroke="none" stroke-width="0.26"/></g>` + "\n" +
		`</svg>`
	if output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	wantReport := []string{
		"attribute version: foreign namespace",
		"element namedview: foreign namespace",
		"attribute label: foreign namespace",
	}
	if got := removed(report); !slices.Equal(got, wantReport) {
		t.Errorf("report %q, want %q", got, wantReport)
	}
}

func TestCheckReportsWhatSanitizeReports(t *testing.T) {
	for _, sample := range samples() {
		_, fromSanitize, sanitizeErr := Sanitize([]byte(sample))
		fromCheck, checkErr := Check([]byte(sample))
		if !reflect.DeepEqual(fromCheck, fromSanitize) || checkErr != nil || sanitizeErr != nil {
			t.Errorf("Check gave %v, %v and Sanitize gave %v, %v for\n%s", removed(fromCheck), checkErr, removed(fromSanitize), sanitizeErr, sample)
		}
	}
	_, checkErr := Check([]byte(`<html xmlns="http://www.w3.org/1999/xhtml"/>`))
	if !errors.Is(checkErr, ErrNotSVG) {
		t.Errorf("Check of a document that is not SVG gave %v", checkErr)
	}
}

func TestCallerSetsItsOwnLimits(t *testing.T) {
	document := []byte(given(`<g><rect width="1" height="1"/></g>`))
	if _, _, err := Sanitize(document); err != nil {
		t.Fatalf("default limits refused three elements: %v", err)
	}
	strict := New(Options{MaxElements: 2})
	if _, _, err := strict.Sanitize(document); !errors.Is(err, ErrTooComplex) {
		t.Errorf("a limit of two elements gave %v for three", err)
	}
	if _, err := strict.Check(document); !errors.Is(err, ErrTooComplex) {
		t.Errorf("Check under a limit of two elements gave %v for three", err)
	}
}

func TestSanitizingTwiceUnderASmallAttributeLimitChangesNothing(t *testing.T) {
	documents := append(samples(), laxSamples()...)
	documents = append(documents, `<svg><use href="#a"/></svg>`, given(`<rect width="1"/>`))
	for limit := 1; limit <= 40; limit++ {
		sanitizer := New(Options{MaxAttributeBytes: limit, AcceptMissingNamespace: true})
		for _, document := range documents {
			once, _, err := sanitizer.Sanitize([]byte(document))
			if err != nil {
				continue
			}
			twice, report, err := sanitizer.Sanitize(once)
			if err != nil || string(twice) != string(once) || !report.Clean() {
				t.Fatalf("limit %d: second pass gave %v, %v\nfirst  %s\nsecond %s", limit, err, removed(report), once, twice)
			}
		}
	}
}

func TestAnUnknownNamespaceDeclarationIsStillMeasured(t *testing.T) {
	document := closed(plainRoot+` xmlns:x="`+strings.Repeat("a", 41)+`"`, "")
	if _, _, err := New(Options{MaxAttributeBytes: 40}).Sanitize([]byte(document)); !errors.Is(err, ErrTooComplex) {
		t.Errorf("got %v, want ErrTooComplex", err)
	}
}

func TestSanitizingTwiceChangesNothing(t *testing.T) {
	for _, sample := range samples() {
		once, _ := sanitize(t, sample)
		twice, report := sanitize(t, once)
		if twice != once {
			t.Errorf("second pass changed the document\nfirst  %s\nsecond %s", once, twice)
		}
		if !report.Clean() {
			t.Errorf("second pass reported %v for\n%s", removed(report), once)
		}
	}
}

func TestAcceptsByteOrderMarkDeclarationAndComments(t *testing.T) {
	input := "\xEF\xBB\xBF" + `<?xml version="1.0" encoding="UTF-8"?>` + "\n<!-- by hand -->\n" +
		given(`<!-- inside --><rect width="1" height="1"/>`) + "\n<!-- after -->\n"
	output, report := sanitize(t, input)
	if want := plain(`<rect width="1" height="1"/>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if !report.Clean() {
		t.Errorf("report is not empty: %v", removed(report))
	}
}

func TestReportsTheStartOfEachTokenInBytes(t *testing.T) {
	input := "\xEF\xBB\xBF<?note?>\r\n" + given("\r\n<text>é</text><g/><script/>\n\t<rect\n onclick=\"x\"/>")
	_, report := sanitize(t, input)
	want := []Removal{
		{KindInstruction, "note", ReasonNotAllowed, 1, 1},
		{KindElement, "script", ReasonNotAllowed, 3, 20},
		{KindAttribute, "onclick", ReasonNotAllowed, 4, 2},
	}
	if !slices.Equal(report.Removals, want) {
		t.Errorf("report %+v, want %+v", report.Removals, want)
	}
}

func TestDropsADoctypeWithoutEntities(t *testing.T) {
	input := `<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">` +
		given(`<rect width="1" height="1"/>`)
	output, report := sanitize(t, input)
	if want := plain(`<rect width="1" height="1"/>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	wantReport := []Removal{{KindDoctype, "DOCTYPE", ReasonNotAllowed, 1, 1}}
	if !reflect.DeepEqual(report.Removals, wantReport) {
		t.Errorf("report %+v, want %+v", report.Removals, wantReport)
	}
}

func TestPlainHrefWinsOverXlinkHref(t *testing.T) {
	for _, body := range []string{
		`<use href="#a" xlink:href="#b"/>`,
		`<use xlink:href="#b" href="#a"/>`,
	} {
		output, report := sanitize(t, given(body))
		if want := linked(`<use xlink:href="#a"/>`); output != want {
			t.Errorf("%s gave\n%s\nwant\n%s", body, output, want)
		}
		if !report.Clean() {
			t.Errorf("%s reported %v", body, removed(report))
		}
	}
}

func TestWritesAPrefixedRootWithoutItsPrefix(t *testing.T) {
	output, report := sanitize(t, `<s:svg xmlns:s="http://www.w3.org/2000/svg"><s:rect width="1" height="1"/></s:svg>`)
	if want := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`; output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if !report.Clean() {
		t.Errorf("report is not empty: %v", removed(report))
	}
}

func TestKeepsTextOnlyInTextElements(t *testing.T) {
	output, report := sanitize(t, given(`<g>stray<text x="1">Hi <tspan>there</tspan></text> </g>`))
	if want := plain(`<g><text x="1">Hi <tspan>there</tspan></text> </g>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if got, want := removed(report), []string{"text g: not allowed"}; !slices.Equal(got, want) {
		t.Errorf("report %q, want %q", got, want)
	}
}

func TestKeepsWhatALinkWraps(t *testing.T) {
	cases := []struct {
		body   string
		want   string
		report []string
	}{
		{
			`<a xlink:href="http://evil.example/" target="_blank" transform="translate(1 2)"><rect width="1" height="1"/></a>`,
			`<g transform="translate(1 2)"><rect width="1" height="1"/></g>`,
			[]string{"attribute href: not allowed", "attribute target: not allowed"},
		},
		{
			`<text>go <a href="https://example.com/">here <a href="#x">now</a></a></text>`,
			`<text>go <tspan>here <tspan>now</tspan></tspan></text>`,
			[]string{"attribute href: not allowed", "attribute href: not allowed"},
		},
		{
			`<a><circle r="1"/></a>`,
			`<g><circle r="1"/></g>`,
			[]string{},
		},
	}
	for _, c := range cases {
		output, report := sanitize(t, given(c.body))
		if output != plain(c.want) {
			t.Errorf("%s gave\n%s\nwant\n%s", c.body, output, plain(c.want))
		}
		if got := removed(report); !slices.Equal(got, c.report) {
			t.Errorf("%s reported %q, want %q", c.body, got, c.report)
		}
	}
}

func TestSecondElementWithTheSameIDLosesIt(t *testing.T) {
	output, report := sanitize(t, given(`<rect id="a" width="1" height="1"/><circle id="a" r="1"/>`))
	if want := plain(`<rect id="a" width="1" height="1"/><circle r="1"/>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if got, want := removed(report), []string{"attribute id: duplicate id"}; !slices.Equal(got, want) {
		t.Errorf("report %q, want %q", got, want)
	}
}

func TestNormalisesWhitespace(t *testing.T) {
	output, report := sanitize(t, given(`<path d="M0 0&#10;L1&#9;1"/><title>a&#13;b</title>`))
	if want := plain(`<path d="M0 0 L1 1"/><title>a` + "\n" + `b</title>`); output != want {
		t.Errorf("got\n%q\nwant\n%q", output, want)
	}
	if !report.Clean() {
		t.Errorf("report is not empty: %v", removed(report))
	}
}

func TestKeepsAReferenceToAMissingID(t *testing.T) {
	body := `<rect width="1" height="1" fill="url(#missing)"/><use xlink:href="#gone"/>`
	output, report := sanitize(t, given(body))
	if want := linked(body); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	if !report.Clean() {
		t.Errorf("report is not empty: %v", removed(report))
	}
}

func TestWritesMarkupInsideCDATAAsText(t *testing.T) {
	output, _ := sanitize(t, given(`<title><![CDATA[</title><script>alert(1)</script>]]></title>`))
	if want := plain(`<title>&lt;/title&gt;&lt;script&gt;alert(1)&lt;/script&gt;</title>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
}

func TestWritesEveryLocalURLTheSameWay(t *testing.T) {
	cases := map[string]string{
		`<rect fill="URL( '#g' )"/>`:                                            `<rect fill="url(#g)"/>`,
		`<rect fill='url("#g") #fff'/>`:                                         `<rect fill="url(#g) #fff"/>`,
		`<rect clip-path="url(  #c  )"/>`:                                       `<rect clip-path="url(#c)"/>`,
		`<rect style="mask: url('#m')"/>`:                                       `<rect mask="url(#m)"/>`,
		`<rect marker-end="url(#arrow.1:2)"/>`:                                  `<rect marker-end="url(#arrow.1:2)"/>`,
		`<rect fill="#FfF8" stroke="rgb(0 0 0 / 50%)"/>`:                        `<rect fill="#FfF8" stroke="rgb(0 0 0 / 50%)"/>`,
		`<text font-family="'Helvetica Neue', &quot;Arial&quot;, sans-serif"/>`: `<text font-family="Helvetica Neue, Arial, sans-serif"/>`,
	}
	for body, want := range cases {
		output, report := sanitize(t, given(body))
		if output != plain(want) {
			t.Errorf("%s gave\n%s\nwant\n%s", body, output, plain(want))
		}
		if !report.Clean() {
			t.Errorf("%s reported %v", body, removed(report))
		}
	}
}

func TestDropsAValueThatIsNotMadeOfItsTokens(t *testing.T) {
	cases := map[string]string{
		`<rect width="1&quot; onload=&quot;x"/>`:    "attribute width: unsafe value",
		`<rect fill="red; background: blue"/>`:      "attribute fill: unsafe value",
		`<rect fill="expression(alert(1))"/>`:       "attribute fill: unsafe value",
		`<rect fill="rgb(calc(1), 0, 0)"/>`:         "attribute fill: unsafe value",
		`<rect transform="javascript(1)"/>`:         "attribute transform: unsafe value",
		`<rect id="a b"/>`:                          "attribute id: unsafe value",
		`<rect color="url(#a)"/>`:                   "attribute color: unsafe value",
		`<rect xml:space="keep"/>`:                  "attribute xml:space: unsafe value",
		`<use xlink:href="#a b"/>`:                  "attribute href: unsafe value",
		`<use xlink:href="other.svg#a"/>`:           "attribute href: external reference",
		`<rect filter="url(other.svg#f)"/>`:         "attribute filter: external reference",
		`<rect mask="#m"/>`:                         "attribute mask: unsafe value",
		`<rect marker-mid="#m"/>`:                   "attribute marker-mid: unsafe value",
		`<rect clip-path="a/b"/>`:                   "attribute clip-path: unsafe value",
		`<rect fill="#zz"/>`:                        "attribute fill: unsafe value",
		`<rect fill="#12345"/>`:                     "attribute fill: unsafe value",
		`<rect transform="#fff"/>`:                  "attribute transform: unsafe value",
		`<rect font-family="x&quot;, url(http:)"/>`: "attribute font-family: unsafe value",
	}
	for body, want := range cases {
		output, report := sanitize(t, given(body))
		element := body[:strings.IndexByte(body, ' ')] + "/>"
		if output != plain(element) {
			t.Errorf("%s gave\n%s\nwant\n%s", body, output, plain(element))
		}
		if got := removed(report); !slices.Equal(got, []string{want}) {
			t.Errorf("%s reported %q, want %q", body, got, want)
		}
	}
}

func TestCutsALongNameInTheReport(t *testing.T) {
	name := strings.Repeat("é", 100)
	_, report := sanitize(t, given(`<rect `+name+`="1"/>`))
	if len(report.Removals) != 1 || report.Removals[0].Name != strings.Repeat("é", 32) {
		t.Errorf("report %+v, want the name cut to 64 bytes on a character boundary", report.Removals)
	}
}
