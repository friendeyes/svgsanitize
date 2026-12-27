// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"slices"
	"strings"
	"testing"
)

var withImages = Options{AllowRasterImages: true}

func pngOf(width, height int) []byte {
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		panic(err)
	}
	return out.Bytes()
}

func jpegOf(width, height int) []byte {
	var out bytes.Buffer
	if err := jpeg.Encode(&out, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		panic(err)
	}
	return out.Bytes()
}

func gifOf(width, height int) []byte {
	var out bytes.Buffer
	if err := gif.Encode(&out, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
		panic(err)
	}
	return out.Bytes()
}

func pngChunk(kind string, data []byte) []byte {
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	chunk = append(chunk, kind...)
	chunk = append(chunk, data...)
	return binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
}

func pngHeader(width, height uint32) []byte {
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], width)
	binary.BigEndian.PutUint32(header[4:], height)
	header[8], header[9] = 8, 2
	return slices.Concat([]byte("\x89PNG\r\n\x1a\n"), pngChunk("IHDR", header), pngChunk("IEND", nil))
}

func sized(content []byte, length int) []byte {
	if len(content) > length {
		panic("the content is already longer")
	}
	return append(slices.Clone(content), make([]byte, length-len(content))...)
}

func dataURI(mediaType string, content []byte) string {
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(content)
}

func picture(link string) string {
	return `<image width="8" height="8" xlink:href="` + link + `"/>`
}

func isCanonicalRaster(link string) bool {
	readers := map[string]func(io.Reader) (image.Config, error){"image/png": png.DecodeConfig, "image/jpeg": jpeg.DecodeConfig}
	for mediaType, read := range readers {
		payload, found := strings.CutPrefix(link, "data:"+mediaType+";base64,")
		if !found {
			continue
		}
		content, err := base64.StdEncoding.Strict().DecodeString(payload)
		if err != nil || base64.StdEncoding.EncodeToString(content) != payload {
			return false
		}
		config, err := read(bytes.NewReader(content))
		return err == nil && config.Width > 0 && config.Height > 0
	}
	return false
}

func embedded(t *testing.T, output string) []byte {
	t.Helper()
	_, rest, found := strings.Cut(output, `;base64,`)
	payload, _, closed := strings.Cut(rest, `"`)
	if !found || !closed {
		t.Fatalf("no embedded image in\n%s", output)
	}
	content, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil {
		t.Fatalf("the embedded image does not decode: %v", err)
	}
	return content
}

func TestKeepsAnEmbeddedRasterImage(t *testing.T) {
	links := map[string]string{
		"a PNG":  dataURI("image/png", pngOf(3, 2)),
		"a JPEG": dataURI("image/jpeg", jpegOf(3, 2)),
	}
	for name, link := range links {
		t.Run(name, func(t *testing.T) {
			for _, attribute := range []string{"href", "xlink:href"} {
				body := `<image x="1" y="2" width="3" height="2" preserveAspectRatio="none" ` + attribute + `="` + link + `"/>`
				output, report := sanitizeWith(t, withImages, given(body+bystander))
				want := linked(`<image x="1" y="2" width="3" height="2" preserveAspectRatio="none" xlink:href="` + link + `"/>` + bystander)
				if output != want {
					t.Errorf("%s gave\n%s\nwant\n%s", attribute, output, want)
				}
				if !report.Clean() {
					t.Errorf("%s reported %v", attribute, removed(report))
				}
			}
		})
	}
}

func TestLeavesAnImageOutWithoutTheOption(t *testing.T) {
	document := given(picture(dataURI("image/png", pngOf(3, 2))) + bystander)
	sanitizers := map[string]*Sanitizer{
		"the zero options":           New(Options{}),
		"only the limits of images":  New(Options{MaxImageBytes: 1 << 20, MaxImagePixels: 1 << 30}),
		"only the namespace option":  New(Options{AcceptMissingNamespace: true}),
		"the package-level function": standard,
	}
	for name, sanitizer := range sanitizers {
		t.Run(name, func(t *testing.T) {
			output, report, err := sanitizer.Sanitize([]byte(document))
			if err != nil {
				t.Fatal(err)
			}
			if want := plain(bystander); string(output) != want {
				t.Errorf("got\n%s\nwant\n%s", output, want)
			}
			if got, want := removed(report), []string{"element image: not allowed"}; !slices.Equal(got, want) {
				t.Errorf("report %q, want %q", got, want)
			}
		})
	}
}

func wrapped(text string, every int, separator string) string {
	var out strings.Builder
	for len(text) > every {
		out.WriteString(text[:every] + separator)
		text = text[every:]
	}
	return out.String() + text
}

func TestWritesAnImageLinkInOneForm(t *testing.T) {
	content := pngOf(3, 2)
	payload := base64.StdEncoding.EncodeToString(content)
	canonical := dataURI("image/png", content)
	links := map[string]string{
		"upper case":                  "DATA:IMAGE/PNG;BASE64," + payload,
		"mixed case":                  "Data:Image/Png;Base64," + payload,
		"whitespace around the value": " \n\t" + canonical + "\n ",
		"a payload wrapped over lines, as editors write it": "data:image/png;base64," + wrapped(payload, 16, "\n      "),
		"line breaks and tabs by character reference":       "data:image/png;base64," + wrapped(payload, 7, "&#10;&#9;&#13;"),
		"a space after the comma":                           "data:image/png;base64, " + payload,
	}
	for name, link := range links {
		t.Run(name, func(t *testing.T) {
			output, report := sanitizeWith(t, withImages, given(picture(link)))
			if want := linked(picture(canonical)); output != want {
				t.Errorf("got\n%s\nwant\n%s", output, want)
			}
			if !report.Clean() {
				t.Errorf("reported %v", removed(report))
			}
		})
	}
	jpegContent := jpegOf(3, 2)
	output, _ := sanitizeWith(t, withImages, given(picture("data:IMAGE/JPEG;base64,"+base64.StdEncoding.EncodeToString(jpegContent))))
	if want := linked(picture(dataURI("image/jpeg", jpegContent))); output != want {
		t.Errorf("a JPEG type in upper case gave\n%s\nwant\n%s", output, want)
	}
}

func TestLeavesOutAnImageThatFailsACheck(t *testing.T) {
	valid := sized(pngOf(2, 2), 100)
	payload := base64.StdEncoding.EncodeToString(valid)
	if !strings.HasSuffix(payload, "AA==") {
		t.Fatalf("the cases below need a payload that ends in AA==, got %s", payload[len(payload)-4:])
	}
	script := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	cases := []struct {
		name   string
		link   string
		reason Reason
	}{
		{"a URL", "http://evil.example/track.png", ReasonExternalReference},
		{"a URL without a scheme", "//evil.example/track.png", ReasonExternalReference},
		{"a file path", "/etc/passwd", ReasonExternalReference},
		{"a file URL", "file:///etc/passwd", ReasonExternalReference},
		{"a relative path", "logo.png", ReasonExternalReference},
		{"an element of the document", "#a", ReasonExternalReference},
		{"an empty link", "", ReasonExternalReference},
		{"a script address", "javascript:alert(1)", ReasonExternalReference},
		{"a scheme that only starts like data", "database:image/png;base64," + payload, ReasonExternalReference},
		{"an SVG", dataURI("image/svg+xml", script), ReasonNotAllowed},
		{"an SVG that is not base64", "data:image/svg+xml,&lt;svg xmlns='http://www.w3.org/2000/svg' onload='alert(1)'/&gt;", ReasonNotAllowed},
		{"a GIF", dataURI("image/gif", gifOf(2, 2)), ReasonNotAllowed},
		{"a WebP type", dataURI("image/webp", valid), ReasonNotAllowed},
		{"an HTML page", dataURI("text/html", script), ReasonNotAllowed},
		{"no type", "data:;base64," + payload, ReasonNotAllowed},
		{"no type and no encoding", "data:," + payload, ReasonNotAllowed},
		{"a PNG that is not base64", "data:image/png," + payload, ReasonNotAllowed},
		{"a parameter before the encoding", "data:image/png;charset=utf-8;base64," + payload, ReasonNotAllowed},
		{"a space inside the type", "data:image/png ;base64," + payload, ReasonNotAllowed},
		{"a space after the scheme", "data: image/png;base64," + payload, ReasonNotAllowed},
		{"a look-alike letter in the encoding", "data:image/png;ba\u017Fe64," + payload, ReasonNotAllowed},
		{"a type that is almost JPEG", "data:image/jpg;base64," + base64.StdEncoding.EncodeToString(jpegOf(2, 2)), ReasonNotAllowed},
		{"no comma", "data:image/png;base64", ReasonNotAllowed},
		{"a JPEG under a PNG type", dataURI("image/png", jpegOf(2, 2)), ReasonUnsafeValue},
		{"a PNG under a JPEG type", dataURI("image/jpeg", valid), ReasonUnsafeValue},
		{"a GIF under a PNG type", dataURI("image/png", gifOf(2, 2)), ReasonUnsafeValue},
		{"an SVG under a PNG type", dataURI("image/png", script), ReasonUnsafeValue},
		{"an HTML page under a JPEG type", dataURI("image/jpeg", []byte(`<html><script>alert(1)</script></html>`)), ReasonUnsafeValue},
		{"an empty payload", "data:image/png;base64,", ReasonUnsafeValue},
		{"base64 without its padding", "data:image/png;base64," + strings.TrimRight(payload, "="), ReasonUnsafeValue},
		{"base64 with half its padding", "data:image/png;base64," + payload[:len(payload)-1], ReasonUnsafeValue},
		{"a character outside the alphabet", "data:image/png;base64," + payload[:8] + "!" + payload[9:], ReasonUnsafeValue},
		{"the URL-safe alphabet", "data:image/png;base64," + payload[:8] + "-_" + payload[10:], ReasonUnsafeValue},
		{"a percent-escape", "data:image/png;base64," + strings.TrimRight(payload, "=") + "%3D%3D", ReasonUnsafeValue},
		{"data after the padding", "data:image/png;base64," + payload + "AAAA", ReasonUnsafeValue},
		{"stray bits in the last group", "data:image/png;base64," + payload[:len(payload)-4] + "AB==", ReasonUnsafeValue},
		{"only the signature of a PNG", dataURI("image/png", valid[:8]), ReasonUnsafeValue},
		{"a PNG cut inside its header", dataURI("image/png", valid[:20]), ReasonUnsafeValue},
		{"a PNG with a checksum that does not match", dataURI("image/png", append(slices.Clone(valid[:29]), 0, 0, 0, 0)), ReasonUnsafeValue},
		{"a PNG of no width", dataURI("image/png", pngHeader(0, 5)), ReasonUnsafeValue},
		{"a PNG of no height", dataURI("image/png", pngHeader(5, 0)), ReasonUnsafeValue},
		{"only the start of a JPEG", dataURI("image/jpeg", jpegOf(2, 2)[:4]), ReasonUnsafeValue},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, attribute := range []string{"href", "xlink:href"} {
				body := `<image width="8" height="8" ` + attribute + `="` + c.link + `"><title>inside</title></image>` + bystander
				output, report := sanitizeWith(t, withImages, given(body))
				if want := plain(bystander); output != want {
					t.Errorf("%s gave\n%s\nwant\n%s", attribute, output, want)
				}
				if got, want := removed(report), []string{"element image: " + string(c.reason)}; !slices.Equal(got, want) {
					t.Errorf("%s reported %q, want %q", attribute, got, want)
				}
			}
		})
	}
	output, report := sanitizeWith(t, withImages, given(`<image width="8" height="8"/>`+bystander))
	if want := plain(bystander); output != want {
		t.Errorf("an image without a link gave\n%s\nwant\n%s", output, want)
	}
	if got, want := removed(report), []string{"element image: not allowed"}; !slices.Equal(got, want) {
		t.Errorf("an image without a link reported %q, want %q", got, want)
	}
}

func TestKeepsEveryByteOfAnImage(t *testing.T) {
	withTrailingData := append(pngOf(3, 2), "<script>alert(1)</script> and whatever else follows the image"...)
	withMetadata := slices.Concat(pngHeader(3, 2)[:33], pngChunk("tEXt", []byte("Comment\x00taken at 44.4268 N, 26.1025 E")), pngChunk("IEND", nil))
	for name, content := range map[string][]byte{"data after the end": withTrailingData, "a text chunk": withMetadata} {
		t.Run(name, func(t *testing.T) {
			output, report := sanitizeWith(t, withImages, given(picture(dataURI("image/png", content))))
			if !bytes.Equal(embedded(t, output), content) {
				t.Errorf("the image changed on the way through")
			}
			if !report.Clean() {
				t.Errorf("reported %v", removed(report))
			}
		})
	}
}

func TestPlainHrefWinsOnAnImage(t *testing.T) {
	first, second := dataURI("image/png", pngOf(1, 1)), dataURI("image/png", pngOf(2, 2))
	for _, body := range []string{
		`<image href="` + first + `" xlink:href="` + second + `"/>`,
		`<image xlink:href="` + second + `" href="` + first + `"/>`,
		`<image href="` + first + `" xlink:href="http://evil.example/a.png"/>`,
	} {
		output, report := sanitizeWith(t, withImages, given(body))
		if want := linked(`<image xlink:href="` + first + `"/>`); output != want {
			t.Errorf("%s gave\n%s\nwant\n%s", body, output, want)
		}
		if !report.Clean() {
			t.Errorf("%s reported %v", body, removed(report))
		}
	}
	output, report := sanitizeWith(t, withImages, given(`<image href="http://evil.example/a.png" xlink:href="`+first+`"/>`))
	if want := plain(``); output != want {
		t.Errorf("an outside href over an embedded xlink:href gave\n%s\nwant\n%s", output, want)
	}
	if got, want := removed(report), []string{"element image: external reference"}; !slices.Equal(got, want) {
		t.Errorf("report %q, want %q", got, want)
	}
}

func TestAnImageFollowsTheRulesOfEveryElement(t *testing.T) {
	link := dataURI("image/png", pngOf(1, 1))
	cases := []struct {
		name   string
		body   string
		want   string
		report []string
	}{
		{
			"feImage stays out",
			`<filter id="f"><feImage xlink:href="` + link + `"/></filter>`,
			plain(`<filter id="f"/>`),
			[]string{"element feImage: not allowed"},
		},
		{
			"handlers and unknown attributes are left out",
			`<image onload="alert(1)" crossorigin="anonymous" image-rendering="pixelated" xlink:href="` + link + `"/>`,
			linked(`<image xlink:href="` + link + `"/>`),
			[]string{"attribute onload: not allowed", "attribute crossorigin: not allowed", "attribute image-rendering: not allowed"},
		},
		{
			"what stands inside follows the element list",
			`<image xlink:href="` + link + `"><title>a photo</title><script>alert(1)</script><set attributeName="href" to="http://evil.example/"/></image>`,
			linked(`<image xlink:href="` + link + `"><title>a photo</title></image>`),
			[]string{"element script: not allowed", "element set: not allowed"},
		},
		{
			"an image inside a title is left out",
			`<title>t<image xlink:href="` + link + `"/></title>`,
			plain(`<title>t</title>`),
			[]string{"element image: not allowed"},
		},
		{
			"a style rule lands on an image",
			`<style>image{opacity:.5}.dim{filter:url(#f)}</style><image class="dim" xlink:href="` + link + `"/>`,
			linked(`<image xlink:href="` + link + `" filter="url(#f)" opacity=".5"/>`),
			[]string{},
		},
		{
			"an image in another namespace is foreign",
			`<image xmlns="http://example.com/" href="` + link + `"/>`,
			plain(``),
			[]string{"element image: foreign namespace"},
		},
		{
			"an image inside something left out is not read",
			`<foreignObject><image xlink:href="` + link + `"/></foreignObject>`,
			plain(``),
			[]string{"element foreignObject: not allowed"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			output, report := sanitizeWith(t, withImages, given(c.body))
			if output != c.want {
				t.Errorf("got\n%s\nwant\n%s", output, c.want)
			}
			if got := removed(report); !slices.Equal(got, c.report) {
				t.Errorf("report %q, want %q", got, c.report)
			}
		})
	}
}

func refuses(t *testing.T, sanitizer *Sanitizer, document string, want error) {
	t.Helper()
	output, report, err := sanitizer.Sanitize([]byte(document))
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
	if output != nil || !report.Clean() {
		t.Errorf("a refused document came back with %d bytes and report %v", len(output), removed(report))
	}
}

func TestRefusesAnImageOverItsByteLimit(t *testing.T) {
	const limit = 512 << 10
	atLimit := sized(pngHeader(1, 1), limit)
	t.Run("an image at the limit is kept, although its attribute is over the attribute limit", func(t *testing.T) {
		link := dataURI("image/png", atLimit)
		if len(link) <= 256<<10 {
			t.Fatalf("the link is %d bytes, the test needs it over the attribute limit", len(link))
		}
		output, report := sanitizeWith(t, withImages, bare(picture(link)))
		if !bytes.Equal(embedded(t, output), atLimit) {
			t.Errorf("the image changed on the way through")
		}
		if !report.Clean() {
			t.Errorf("reported %v", removed(report))
		}
	})
	t.Run("one byte more is refused", func(t *testing.T) {
		refuses(t, New(withImages), bare(picture(dataURI("image/png", sized(atLimit, limit+1)))), ErrTooComplex)
	})
	t.Run("a payload that is over the limit and is no image is refused too", func(t *testing.T) {
		refuses(t, New(withImages), bare(picture("data:image/png;base64,"+strings.Repeat("A", 700_000))), ErrTooComplex)
	})
	t.Run("without the option the attribute limit refuses it, as before", func(t *testing.T) {
		refuses(t, New(Options{}), bare(picture(dataURI("image/png", atLimit))), ErrTooComplex)
	})
	t.Run("a caller sets the limit", func(t *testing.T) {
		small := New(Options{AllowRasterImages: true, MaxImageBytes: 100})
		if _, _, err := small.Sanitize([]byte(bare(picture(dataURI("image/png", sized(pngHeader(1, 1), 100)))))); err != nil {
			t.Errorf("an image at the limit was refused: %v", err)
		}
		refuses(t, small, bare(picture(dataURI("image/png", sized(pngHeader(1, 1), 101)))), ErrTooComplex)
	})
	t.Run("the input limit still applies", func(t *testing.T) {
		generous := New(Options{AllowRasterImages: true, MaxImageBytes: 2 << 20})
		refuses(t, generous, bare(picture(dataURI("image/png", sized(pngHeader(1, 1), 900<<10)))), ErrTooLarge)
	})
	t.Run("the attribute limit still measures the other attributes of an image", func(t *testing.T) {
		body := `<image aria-label="` + strings.Repeat("a", 256<<10+1) + `" xlink:href="` + dataURI("image/png", pngOf(1, 1)) + `"/>`
		refuses(t, New(withImages), bare(body), ErrTooComplex)
	})
	t.Run("a long link that is no image is left out, not refused", func(t *testing.T) {
		output, report := sanitizeWith(t, withImages, bare(picture("http://evil.example/"+strings.Repeat("a", 300<<10))+bystander))
		if want := only(bystander); output != want {
			t.Errorf("got\n%s\nwant\n%s", output, want)
		}
		if got, want := removed(report), []string{"element image: external reference"}; !slices.Equal(got, want) {
			t.Errorf("report %q, want %q", got, want)
		}
	})
}

func drawnByUses(link string, uses int) string {
	return bare(`<defs><image id="i" width="1" height="1" xlink:href="` + link + `"/></defs>` + strings.Repeat(`<use xlink:href="#i"/>`, uses))
}

func drawnByAPattern(link string, shapes int) string {
	pattern := `<pattern id="p" width="1" height="1"><image width="1" height="1" xlink:href="` + link + `"/></pattern>`
	return bare(pattern + `<g fill="url(#p)">` + strings.Repeat(`<rect width="1" height="1"/>`, shapes) + `</g>`)
}

func drawnByAMask(link string, shapes int) string {
	mask := `<mask id="m"><image width="1" height="1" xlink:href="` + link + `"/></mask>`
	return bare(mask + strings.Repeat(`<rect width="1" height="1" mask="url(#m)"/>`, shapes))
}

func drawnByAMarker(link string, points int) string {
	marker := `<marker id="m"><image width="1" height="1" xlink:href="` + link + `"/></marker>`
	return bare(marker + fmt.Sprintf(`<path d="%s" marker-mid="url(#m)"/>`, vertices(points)))
}

func drawnThroughAMarkersContext(link, markerFill string, points int) string {
	pattern := `<pattern id="p" width="1" height="1"><image width="1" height="1" xlink:href="` + link + `"/></pattern>`
	marker := `<marker id="m"><path d="M0 0L2 1L0 2z" fill="` + markerFill + `"/></marker>`
	return bare(pattern + marker + fmt.Sprintf(`<path d="%s" fill="url(#p)" marker-mid="url(#m)"/>`, vertices(points)))
}

func drawnThroughAUsesContext(link, shapeFill string, shapes int) string {
	pattern := `<pattern id="p" width="1" height="1"><image width="1" height="1" xlink:href="` + link + `"/></pattern>`
	symbol := `<symbol id="s"><g fill="#f00">` + strings.Repeat(`<rect width="1" height="1" fill="`+shapeFill+`"/>`, shapes) + `</g></symbol>`
	return bare(pattern + symbol + `<use xlink:href="#s" fill="url(#p)"/>`)
}

func TestCountsThePixelsImagesDraw(t *testing.T) {
	tile := dataURI("image/png", pngHeader(100, 100))
	dot := dataURI("image/png", pngHeader(1, 1))
	half := dataURI("image/png", pngHeader(4096, 2048))
	cases := []struct {
		name     string
		document string
		refused  bool
	}{
		{"one image of 4 096 by 4 096", bare(picture(dataURI("image/png", pngHeader(4096, 4096)))), false},
		{"one image of 4 097 by 4 096", bare(picture(dataURI("image/png", pngHeader(4097, 4096)))), true},
		{"huge dimensions in a file of 45 bytes", bare(picture(dataURI("image/png", pngHeader(50_000, 50_000)))), true},
		{"the largest dimensions a JPEG can declare", bare(picture(dataURI("image/jpeg", largestJPEG()))), true},
		{"two images that fill the limit together", bare(picture(half) + picture(half)), false},
		{"one pixel more than the limit", bare(picture(half) + picture(half) + picture(dot)), true},
		{"an image of 10 000 pixels used 1 676 times", drawnByUses(tile, 1_676), false},
		{"an image of 10 000 pixels used 1 677 times", drawnByUses(tile, 1_677), true},
		{"a pattern with the image on 1 000 shapes", drawnByAPattern(tile, 1_000), false},
		{"a pattern with the image on 2 000 shapes", drawnByAPattern(tile, 2_000), true},
		{"a mask with the image on 1 000 shapes", drawnByAMask(tile, 1_000), false},
		{"a mask with the image on 2 000 shapes", drawnByAMask(tile, 2_000), true},
		{"a marker with the image on a path of 100 points", drawnByAMarker(tile, 100), false},
		{"a marker with the image on a path of 1 000 points", drawnByAMarker(tile, 1_000), true},
		{"a marker that sets its own paint, on a path filled with the image", drawnThroughAMarkersContext(tile, "#000", 1_000), false},
		{"a marker that paints with the fill of its path, 100 points", drawnThroughAMarkersContext(tile, "context-fill", 100), false},
		{"a marker that paints with the fill of its path, 1 000 points", drawnThroughAMarkersContext(tile, "context-fill", 1_000), true},
		{"a symbol that sets its own paint, used with the image as fill", drawnThroughAUsesContext(tile, "#000", 1_000), false},
		{"a symbol of 100 shapes that paint with the fill of its use", drawnThroughAUsesContext(tile, "context-fill", 100), false},
		{"a symbol of 1 000 shapes that paint with the fill of its use", drawnThroughAUsesContext(tile, "context-fill", 1_000), true},
		{"one pixel in a marker that paints with the fill of its path", drawnThroughAMarkersContext(dot, "context-fill", 1_000), false},
		{"one pixel used 1 677 times", drawnByUses(dot, 1_677), false},
		{"one pixel in a pattern on 2 000 shapes", drawnByAPattern(dot, 2_000), false},
		{"one pixel in a mask on 2 000 shapes", drawnByAMask(dot, 2_000), false},
		{"one pixel in a marker on a path of 1 000 points", drawnByAMarker(dot, 1_000), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.refused {
				refuses(t, New(withImages), c.document, ErrTooComplex)
				return
			}
			if _, _, err := New(withImages).Sanitize([]byte(c.document)); err != nil {
				t.Errorf("refused: %v", err)
			}
		})
	}
	t.Run("the largest dimensions a PNG can declare are never kept", func(t *testing.T) {
		document := bare(picture(dataURI("image/png", pngHeader(1<<31-1, 1<<31-1))) + bystander)
		output, report, err := New(withImages).Sanitize([]byte(document))
		if err != nil {
			if !errors.Is(err, ErrTooComplex) {
				t.Errorf("got %v, want ErrTooComplex or the image left out", err)
			}
			return
		}
		if want := only(bystander); string(output) != want {
			t.Errorf("got\n%s\nwant\n%s", output, want)
		}
		if got, want := removed(report), []string{"element image: unsafe value"}; !slices.Equal(got, want) {
			t.Errorf("report %q, want %q", got, want)
		}
	})
	t.Run("a caller sets the limit", func(t *testing.T) {
		small := New(Options{AllowRasterImages: true, MaxImagePixels: 100})
		if _, _, err := small.Sanitize([]byte(bare(picture(dataURI("image/png", pngHeader(10, 10)))))); err != nil {
			t.Errorf("an image at the limit was refused: %v", err)
		}
		refuses(t, small, bare(picture(dataURI("image/png", pngHeader(11, 10)))), ErrTooComplex)
		generous := New(Options{AllowRasterImages: true, MaxImagePixels: 1 << 26})
		if _, _, err := generous.Sanitize([]byte(drawnByUses(tile, 1_677))); err != nil {
			t.Errorf("a higher limit refused: %v", err)
		}
	})
}

func largestJPEG() []byte {
	content := jpegOf(1, 1)
	frame := bytes.Index(content, []byte{0xFF, 0xC0})
	if frame < 0 {
		panic("no frame header in the JPEG")
	}
	binary.BigEndian.PutUint16(content[frame+5:], 0xFFFF)
	binary.BigEndian.PutUint16(content[frame+7:], 0xFFFF)
	return content
}

func rasterSamples() []string {
	pngLink, jpegLink := dataURI("image/png", pngOf(3, 2)), dataURI("image/jpeg", jpegOf(3, 2))
	tile := dataURI("image/png", pngHeader(100, 100))
	return []string{
		given(picture(pngLink) + bystander),
		given(`<image x="1" y="2" width="3" height="2" href="` + jpegLink + `"/>`),
		given(picture("DATA:IMAGE/PNG;BASE64, " + wrapped(pngLink[len("data:image/png;base64,"):], 16, "\n  "))),
		given(`<image href="` + pngLink + `" xlink:href="` + jpegLink + `"><title>a photo</title></image>`),
		given(`<style>image{opacity:.5}</style><image class="a" style="filter:url(#f)" xlink:href="` + pngLink + `"/>`),
		given(picture("http://evil.example/track.png") + picture(dataURI("image/svg+xml", []byte(`<svg/>`))) + picture(pngLink[:40]) + bystander),
		given(`<filter id="f"><feImage xlink:href="` + pngLink + `"/></filter>` + picture(dataURI("image/png", jpegOf(2, 2)))),
		drawnByUses(tile, 20),
		drawnByAPattern(tile, 20),
		drawnByAMask(tile, 20),
		drawnByAMarker(tile, 20),
		bare(picture(dataURI("image/png", append(pngOf(3, 2), "trailing"...)))),
	}
}

func TestSanitizingTwiceWithImagesChangesNothing(t *testing.T) {
	for _, sample := range rasterSamples() {
		once, _ := sanitizeWith(t, withImages, sample)
		twice, report := sanitizeWith(t, withImages, once)
		if twice != once {
			t.Errorf("second pass changed the document\nfirst  %s\nsecond %s", once, twice)
		}
		if !report.Clean() {
			t.Errorf("second pass reported %v for\n%s", removed(report), once)
		}
	}
}
