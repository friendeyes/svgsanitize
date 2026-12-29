// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
)

const (
	dataScheme     = "data:"
	base64Encoding = ";base64"
)

type rasterFormat struct {
	mediaType  string
	readHeader func(io.Reader) (image.Config, error)
}

// Each reader is called by the declared type, never through image.DecodeConfig:
// a format the calling program registered must not see untrusted bytes.
var rasterFormats = []rasterFormat{
	{"image/png", png.DecodeConfig},
	{"image/jpeg", jpeg.DecodeConfig},
}

type raster struct {
	link   string
	pixels int
}

func (p *parser) raster(attrs []xml.Attr) (raster, Reason, error) {
	link, found := "", false
	for _, a := range attrs {
		if p.isLink(a.Name) && (!found || a.Name.Space == "") {
			link, found = a.Value, true
		}
	}
	if !found {
		return raster{}, ReasonNotAllowed, nil
	}
	return readRaster(link, p.limits)
}

func readRaster(link string, limits Options) (raster, Reason, error) {
	link = strings.TrimSpace(link)
	if len(link) < len(dataScheme) || !equalIgnoringASCIICase(link[:len(dataScheme)], dataScheme) {
		return raster{}, ReasonExternalReference, nil
	}
	header, payload, found := strings.Cut(link[len(dataScheme):], ",")
	format, known := rasterFormatOf(header)
	if !found || !known {
		return raster{}, ReasonNotAllowed, nil
	}
	payload = withoutSpaces(payload)
	if len(payload)%4 != 0 {
		return raster{}, ReasonUnsafeValue, nil
	}
	if decodedLength(payload) > limits.MaxImageBytes {
		return raster{}, "", tooComplex("image larger than %d bytes", limits.MaxImageBytes)
	}
	content, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil {
		return raster{}, ReasonUnsafeValue, nil
	}
	config, err := format.readHeader(bytes.NewReader(content))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return raster{}, ReasonUnsafeValue, nil
	}
	if config.Width > limits.MaxImagePixels/config.Height {
		return raster{}, "", tooComplex("images draw more than %d pixels", limits.MaxImagePixels)
	}
	return raster{
		link:   rasterLink(format.mediaType, content),
		pixels: config.Width * config.Height,
	}, "", nil
}

func rasterLink(mediaType string, content []byte) string {
	prefix := dataScheme + mediaType + base64Encoding + ","
	// For small images the stream encoder's buffer costs more than the copies it saves.
	if len(content) < 512 {
		return prefix + base64.StdEncoding.EncodeToString(content)
	}
	var out strings.Builder
	out.Grow(len(prefix) + base64.StdEncoding.EncodedLen(len(content)))
	out.WriteString(prefix)
	encoder := base64.NewEncoder(base64.StdEncoding, &out)
	// A strings.Builder cannot return a write error. Close flushes the last group.
	encoder.Write(content)
	encoder.Close()
	return out.String()
}

func rasterFormatOf(header string) (rasterFormat, bool) {
	for _, format := range rasterFormats {
		if equalIgnoringASCIICase(header, format.mediaType+base64Encoding) {
			return format, true
		}
	}
	return rasterFormat{}, false
}

func equalIgnoringASCIICase(text, lower string) bool {
	if len(text) != len(lower) {
		return false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if 'A' <= c && c <= 'Z' {
			c |= 0x20
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

func withoutSpaces(text string) string {
	if !strings.ContainsAny(text, " \t\r\n") {
		return text
	}
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		if !isSpaceByte(text[i]) {
			out = append(out, text[i])
		}
	}
	return string(out)
}

func decodedLength(payload string) int {
	length := len(payload) / 4 * 3
	for padding := 0; padding < 2 && strings.HasSuffix(payload[:len(payload)-padding], "="); padding++ {
		length--
	}
	return length
}
