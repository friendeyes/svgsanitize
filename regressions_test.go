// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func vertices(count int) string {
	var d strings.Builder
	d.WriteString("M0 0")
	for i := 1; i < count; i++ {
		fmt.Fprintf(&d, " %d %d", i, i)
	}
	return d.String()
}

func markerBomb(levels, perLevel int) string {
	var body strings.Builder
	for level := 1; level <= levels; level++ {
		next := ""
		if level < levels {
			next = fmt.Sprintf(` marker-mid="url(#m%d)"`, level+1)
		}
		fmt.Fprintf(&body, `<marker id="m%d"><path d="%s"%s/></marker>`, level, vertices(perLevel), next)
	}
	fmt.Fprintf(&body, `<path d="%s" marker-mid="url(#m1)"/>`, vertices(perLevel))
	return bare(body.String())
}

func inheritedPaintBomb(levels, perLevel int) string {
	var body strings.Builder
	rects := strings.Repeat(`<rect width="1" height="1"/>`, perLevel)
	for level := 1; level <= levels; level++ {
		fill := ""
		if level < levels {
			fill = fmt.Sprintf(` fill="url(#p%d)"`, level+1)
		}
		fmt.Fprintf(&body, `<pattern id="p%d" width="1" height="1"><g%s>%s</g></pattern>`, level, fill, rects)
	}
	fmt.Fprintf(&body, `<g fill="url(#p1)">%s</g>`, rects)
	return bare(body.String())
}

func tiledGroup(shapes int) string {
	pattern := `<pattern id="p" width="1" height="1">` + strings.Repeat(`<rect width="1" height="1" fill="red"/>`, 10) + `</pattern>`
	return bare(pattern + `<g fill="url(#p)">` + strings.Repeat(`<rect width="1" height="1"/>`, shapes) + `</g>`)
}

func usedSymbol(inheritedFill string) string {
	pattern := `<pattern id="p" width="1" height="1">` + strings.Repeat(`<rect width="1" height="1" fill="red"/>`, 10) + `</pattern>`
	symbol := `<symbol id="s">` + strings.Repeat(`<rect width="1" height="1"/>`, 100) + `</symbol>`
	return bare(pattern + symbol + `<g` + inheritedFill + `>` + strings.Repeat(`<use xlink:href="#s"/>`, 100) + `</g>`)
}

func contextPaint(markerFill, symbolFill string) string {
	pattern := `<pattern id="p" width="1" height="1">` + strings.Repeat(`<rect width="1" height="1" fill="#f00"/>`, 600) + `</pattern>`
	marker := `<marker id="m"><path d="M0 0L2 1L0 2z" fill="` + markerFill + `"/></marker>`
	symbol := `<symbol id="s"><g fill="#f00">` + strings.Repeat(`<rect width="1" height="1" fill="`+symbolFill+`"/>`, 100) + `</g></symbol>`
	drawn := `<path d="` + vertices(100) + `" fill="url(#p)" marker-mid="url(#m)"/><use xlink:href="#s" fill="url(#p)"/>`
	return bare(pattern + marker + symbol + drawn)
}

func TestCountsWhatInheritanceAndMarkersDraw(t *testing.T) {
	cases := []struct {
		name     string
		document string
		refused  bool
	}{
		{"markers that draw markers at every vertex", markerBomb(15, 100), true},
		{"patterns inherited by every shape of the next pattern", inheritedPaintBomb(15, 100), true},
		{"an inherited pattern on 8 000 shapes", tiledGroup(8_000), false},
		{"an inherited pattern on 9 000 shapes", tiledGroup(9_000), true},
		{"a symbol used a hundred times", usedSymbol(``), false},
		{"a symbol used a hundred times under an inherited pattern", usedSymbol(` fill="url(#p)"`), true},
		{"a marker and a symbol that set their own paint", contextPaint("#000", "#000"), false},
		{"a marker that paints with the fill of its path", contextPaint("context-fill", "#000"), true},
		{"a symbol that paints with the fill of its use", contextPaint("#000", "context-fill"), true},
		{"a marker that paints with the fill of its path, in upper case", contextPaint("CONTEXT-FILL", "#000"), true},
		{"a symbol that paints with the fill of its use, in mixed case", contextPaint("#000", "Context-Fill"), true},
		{"a marker that paints with the stroke of its path, in upper case", contextPaint("CONTEXT-STROKE", "#000"), true},
		{"a named colour over an inherited pattern counts both", bare(`<pattern id="p" width="1" height="1">` + strings.Repeat(`<rect width="1" height="1" fill="#f00"/>`, 10) + `</pattern><g fill="url(#p)">` + strings.Repeat(`<rect width="1" height="1" fill="red"/>`, 9_000) + `</g>`), true},
		{"a hex colour over an inherited pattern replaces it", bare(`<pattern id="p" width="1" height="1">` + strings.Repeat(`<rect width="1" height="1" fill="#f00"/>`, 10) + `</pattern><g fill="url(#p)">` + strings.Repeat(`<rect width="1" height="1" fill="#f00"/>`, 9_000) + `</g>`), false},
		{"a gradient inherited by 2 000 shapes", bare(`<linearGradient id="g"><stop offset="0"/><stop offset="1"/></linearGradient><g fill="url(#g)">` + strings.Repeat(`<rect width="1" height="1"/>`, 2_000) + `</g>`), false},
		{"an arrowhead on a long path", bare(`<marker id="m"><path d="M0 0L2 1L0 2z"/></marker><path d="` + vertices(2_000) + `" marker-end="url(#m)" marker-mid="url(#m)"/>`), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := Sanitize([]byte(c.document))
			if c.refused && !errors.Is(err, ErrTooComplex) {
				t.Errorf("got %v, want ErrTooComplex", err)
			}
			if !c.refused && err != nil {
				t.Errorf("an ordinary document was refused: %v", err)
			}
		})
	}
}

func TestRefusesACycleThroughInheritance(t *testing.T) {
	cycles := map[string]string{
		"a marker inherited by its own content":      `<g marker-mid="url(#m)"><marker id="m"><path d="M0 0 1 1 2 2"/></marker><path d="M0 0 1 1 2 2"/></g>`,
		"a pattern inherited by its own content":     `<g fill="url(#p)"><pattern id="p" width="1" height="1"><rect width="1" height="1"/></pattern></g>`,
		"a pattern inherited through a rule":         `<style>g{fill:url(#p)}</style><g><pattern id="p" width="1" height="1"><rect width="1" height="1"/></pattern></g>`,
		"a stroke inherited from a style on a group": `<g style="stroke:url(#p)"><pattern id="p" width="1" height="1"><circle r="1"/></pattern></g>`,
	}
	for name, body := range cycles {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(bare(body))); !errors.Is(err, ErrTooComplex) {
				t.Errorf("got %v, want ErrTooComplex", err)
			}
		})
	}
	notCycles := map[string]string{
		"content that sets its own paint":              `<g fill="url(#p)"><pattern id="p" width="1" height="1"><rect width="1" height="1" fill="#f00" stroke="none"/></pattern><rect width="1" height="1"/></g>`,
		"a gradient defined inside the group it fills": `<g fill="url(#g)"><linearGradient id="g"><stop offset="0"/></linearGradient><rect width="1" height="1"/></g>`,
	}
	for name, body := range notCycles {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Sanitize([]byte(bare(body))); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
}

func TestAStyleRuleDoesNotMultiplyTheWork(t *testing.T) {
	document := oneRuleManySelectors(1 << 20)
	start := time.Now()
	if _, _, err := Sanitize(document); err != nil {
		t.Fatalf("refused: %v", err)
	}
	if elapsed := time.Since(start); elapsed > raceDetectorSlowdown*time.Second {
		t.Errorf("%d bytes of one style rule took %v", len(document), elapsed)
	}
}

func TestAStyleRuleOverExistingAttributesDoesNotMultiplyTheMemory(t *testing.T) {
	for _, attribute := range []string{"fill", "stroke", "marker-mid"} {
		t.Run(attribute, func(t *testing.T) {
			rule := `<style>g{` + attribute + `:` + strings.Repeat("url(#a)", 35_000) + `}</style>`
			document := []byte(bare(rule + strings.Repeat(`<g `+attribute+`=""/>`, 200)))
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			_, _, err := Sanitize(document)
			runtime.ReadMemStats(&after)
			if !errors.Is(err, ErrTooComplex) {
				t.Errorf("got %v, want ErrTooComplex", err)
			}
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 32<<20 {
				t.Errorf("%d bytes of input allocated %d bytes", len(document), allocated)
			}
		})
	}
}

func TestAReplacedAttributeCountsOnlyWhatItAdds(t *testing.T) {
	long := strings.Repeat("a", 400)
	document := bare(`<style>.long{font-family:` + long + `}.short{font-family:b}</style>` +
		strings.Repeat(`<g class="short" font-family="`+long+`"/>`, 3) +
		strings.Repeat(`<g class="long" font-family="b"/>`, 4))
	if _, _, err := New(Options{MaxInputBytes: len(document)}).Sanitize([]byte(document)); err != nil {
		t.Errorf("a document that does not outgrow its input was refused: %v", err)
	}
}

func TestHoldsOnlyTextInTitleAndDesc(t *testing.T) {
	output, report := sanitize(t, given(`<desc>a<title/>b</desc><title><g/><tspan>t</tspan>c</title>`))
	if want := plain(`<desc>ab</desc><title>c</title>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
	want := []string{"element title: not allowed", "element g: not allowed", "element tspan: not allowed"}
	if got := removed(report); !slices.Equal(got, want) {
		t.Errorf("report %q, want %q", got, want)
	}
}

func TestAReportListsUpToItsLimit(t *testing.T) {
	document := []byte(bare(strings.Repeat(`<rect onclick="a"/>`, 1_500)))
	_, report, err := Sanitize(document)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Removals) != 1_000 || report.Omitted != 500 {
		t.Errorf("default limit: %d listed and %d omitted, want 1000 and 500", len(report.Removals), report.Omitted)
	}
	_, report, err = New(Options{MaxReportedRemovals: 3}).Sanitize(document)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Removals) != 3 || report.Omitted != 1_497 || report.Clean() {
		t.Errorf("limit of 3: %d listed and %d omitted, want 3 and 1497", len(report.Removals), report.Omitted)
	}
	_, report, _ = Sanitize([]byte(bare(`<rect onclick="a"/>`)))
	if len(report.Removals) != 1 || report.Omitted != 0 {
		t.Errorf("under the limit: %d listed and %d omitted, want 1 and 0", len(report.Removals), report.Omitted)
	}
}

func TestEscapesAnApostropheInAnAttribute(t *testing.T) {
	output, _ := sanitize(t, given(`<rect aria-label="x' onload='alert(1)"/>`))
	if want := plain(`<rect aria-label="x&#39; onload=&#39;alert(1)"/>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
}

func TestARuleForLinksLandsOnTheLink(t *testing.T) {
	output, _ := sanitize(t, given(`<style>a{fill:red}g{stroke:blue}tspan{stroke:blue}</style><a><rect/></a><text><a>t</a></text>`))
	if want := plain(`<g fill="red"><rect/></g><text><tspan fill="red">t</tspan></text>`); output != want {
		t.Errorf("got\n%s\nwant\n%s", output, want)
	}
}
