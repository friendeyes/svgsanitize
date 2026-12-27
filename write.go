// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"unicode/utf8"
)

type writer struct {
	out   bytes.Buffer
	limit int
}

func render(d *document, limit int) ([]byte, error) {
	w := &writer{limit: limit}
	w.out.WriteString(`<svg xmlns="` + svgNamespace + `"`)
	if d.links {
		w.out.WriteString(` xmlns:xlink="` + xlinkNamespace + `"`)
	}
	if !w.rest(d.root) {
		return nil, tooLong(limit)
	}
	return w.out.Bytes(), nil
}

func (w *writer) element(n *node) bool {
	w.out.WriteByte('<')
	w.out.WriteString(n.name)
	return w.rest(n)
}

func (w *writer) rest(n *node) bool {
	for _, a := range n.attrs {
		w.out.WriteByte(' ')
		w.out.WriteString(a.name)
		w.out.WriteString(`="`)
		escape(&w.out, a.value, true)
		w.out.WriteByte('"')
	}
	if len(n.children) == 0 {
		w.out.WriteString("/>")
		return w.fits()
	}
	w.out.WriteByte('>')
	for _, c := range n.children {
		if c.element == nil {
			escape(&w.out, c.text, false)
		} else if !w.element(c.element) {
			return false
		}
		if !w.fits() {
			return false
		}
	}
	w.out.WriteString("</")
	w.out.WriteString(n.name)
	w.out.WriteByte('>')
	return w.fits()
}

func (w *writer) fits() bool {
	return w.out.Len() <= w.limit
}

func escape(out *bytes.Buffer, text string, inAttribute bool) {
	written := 0
	for i := 0; i < len(text); {
		r, width := utf8.DecodeRuneInString(text[i:])
		replacement := ""
		switch {
		case r == '&':
			replacement = "&amp;"
		case r == '<':
			replacement = "&lt;"
		case r == '>':
			replacement = "&gt;"
		case r == '"' && inAttribute:
			replacement = "&quot;"
		case r == '\'' && inAttribute:
			replacement = "&#39;"
		case inAttribute && (r == '\t' || r == '\n' || r == '\r'):
			replacement = " "
		case r == '\r':
			replacement = "\n"
		case r == utf8.RuneError && width == 1, !isXMLCharacter(r):
			replacement = "\uFFFD"
		}
		if replacement != "" {
			out.WriteString(text[written:i])
			out.WriteString(replacement)
			written = i + width
		}
		i += width
	}
	out.WriteString(text[written:])
}

func isXMLCharacter(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' ||
		0x20 <= r && r <= 0xD7FF ||
		0xE000 <= r && r <= 0xFFFD ||
		0x10000 <= r && r <= 0x10FFFF
}
