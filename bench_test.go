// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ordinaryDocument() []byte {
	var body strings.Builder
	body.WriteString(`<style>.st0{fill:#E30613;}.st1{fill:none;stroke:#1D1D1B;stroke-width:2;stroke-miterlimit:10;}</style>`)
	for i := 0; i < 4_000; i++ {
		fmt.Fprintf(&body, `<path class="st%d" d="M%d,10c5.5,0,10,4.5,10,10s-4.5,10-10,10S0,25.5,0,20S4.5,10,%d,10z"/>`+"\n", i%2, i, i)
	}
	return []byte(bare(body.String()))
}

func cascadeWorstCase() []byte {
	var body strings.Builder
	names := make([]string, 2_000)
	body.WriteString(`<style>`)
	for i := range names {
		names[i] = fmt.Sprintf("c%d", i)
		fmt.Fprintf(&body, `.c%d{fill:#000;stroke:#000;opacity:1}`, i)
	}
	body.WriteString(`</style>`)
	everyClass := strings.Join(names, " ")
	for i := 0; i < 60; i++ {
		body.WriteString(`<g class="` + everyClass + `"/>`)
	}
	return []byte(bare(body.String()))
}

func universalRule() []byte {
	var rule strings.Builder
	for _, p := range properties {
		if p.kind == kindPlain {
			rule.WriteString(p.name + ":inherit;")
		}
	}
	return []byte(bare(`<style>*{` + rule.String() + `}</style>` + strings.Repeat("<g/>", 9_000)))
}

func oneRuleManySelectors(size int) []byte {
	var rule strings.Builder
	rule.WriteString(`<style>` + strings.Repeat("a,", 1_999) + `a{`)
	for _, p := range properties {
		if p.name != "fill" {
			rule.WriteString(p.name + ":a;")
		}
	}
	const repeated = "fill:a;"
	room := size - rule.Len() - len(bare(`}</style>`))
	rule.WriteString(strings.Repeat(repeated, room/len(repeated)))
	rule.WriteString(`}</style>`)
	return []byte(bare(rule.String()))
}

func run(b *testing.B, document []byte, refused bool) {
	runWith(b, standard, document, refused)
}

func runWith(b *testing.B, sanitizer *Sanitizer, document []byte, refused bool) {
	b.SetBytes(int64(len(document)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := sanitizer.Sanitize(document); (err != nil) != refused {
			b.Fatalf("refused is %v, want %v: %v", err != nil, refused, err)
		}
	}
}

func BenchmarkOrdinaryDocument(b *testing.B) {
	run(b, ordinaryDocument(), false)
}

func BenchmarkSmallIcon(b *testing.B) {
	run(b, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M1 0L10 3Z" fill="#abc"/></svg>`), false)
}

func BenchmarkPathsWithoutCSS(b *testing.B) {
	paths := strings.Repeat(`<path d="M1 0L10 3Z" fill="#abc"/>`, 4_000)
	run(b, []byte(bare(paths)), false)
}

func BenchmarkExports(b *testing.B) {
	images := New(withImages)
	for _, c := range []struct {
		name      string
		sanitizer *Sanitizer
	}{
		{"figma-check-mark", standard},
		{"inkscape-fleet-seal", standard},
		{"matplotlib-line-chart-text", standard},
		{"matplotlib-heatmap", images},
		{"jpeg-in-svg-emblem", images},
	} {
		b.Run(c.name, func(b *testing.B) {
			document, err := os.ReadFile(filepath.Join(exportsFolder, c.name+".svg"))
			if err != nil {
				b.Fatal(err)
			}
			runWith(b, c.sanitizer, document, false)
		})
	}
}

func BenchmarkCascadeWorstCase(b *testing.B) {
	run(b, cascadeWorstCase(), false)
}

func BenchmarkOneRuleManySelectors(b *testing.B) {
	run(b, oneRuleManySelectors(1<<20), false)
}

func BenchmarkUniversalRule(b *testing.B) {
	run(b, universalRule(), true)
}

func BenchmarkReferenceBomb(b *testing.B) {
	run(b, []byte(fanOut(12)), true)
}

func BenchmarkEntityBomb(b *testing.B) {
	run(b, []byte(entityDocuments["entities that expand each other"]), true)
}

func BenchmarkLargestImage(b *testing.B) {
	largest := sized(pngHeader(4096, 4096), 512<<10)
	runWith(b, New(withImages), []byte(bare(picture(dataURI("image/png", largest)))), false)
}

func BenchmarkSmallImages(b *testing.B) {
	tile := picture(dataURI("image/png", pngOf(1, 1)))
	runWith(b, New(withImages), []byte(bare(strings.Repeat(tile, 128))), false)
}

func BenchmarkImageDrawnManyTimes(b *testing.B) {
	tile := dataURI("image/png", pngHeader(100, 100))
	runWith(b, New(withImages), []byte(drawnByUses(tile, 1_676)), false)
}

func BenchmarkImageDrawnTooManyTimes(b *testing.B) {
	tile := dataURI("image/png", pngHeader(100, 100))
	runWith(b, New(withImages), []byte(drawnByAPattern(tile, 9_000)), true)
}
