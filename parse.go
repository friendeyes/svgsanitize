// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

type position struct {
	line   int
	column int
}

type attribute struct {
	name  string
	value string
}

type child struct {
	element *node
	text    string
}

type node struct {
	name       string
	styledAs   string
	at         position
	attrs      []attribute
	classes    []string
	style      string
	children   []child
	inherited  *inherited
	pixels     int
	replaces   uint8
	contextual bool
	measure    measure
}

type styleSheet struct {
	at   position
	text string
}

type document struct {
	root        *node
	sheets      []styleSheet
	removals    []Removal
	omitted     int
	maxRemovals int
	links       bool
}

func (n *node) attr(name string) (string, bool) {
	for _, a := range n.attrs {
		if a.name == name {
			return a.value, true
		}
	}
	return "", false
}

func (n *node) set(name, value string) {
	for i := range n.attrs {
		if n.attrs[i].name == name {
			n.attrs[i].value = value
			return
		}
	}
	n.attrs = append(n.attrs, attribute{name, value})
}

type locator struct {
	input  []byte
	offset int
	line   int
	column int
}

func (l *locator) at(offset int) position {
	for l.offset < offset && l.offset < len(l.input) {
		if l.input[l.offset] == '\n' {
			l.line++
			l.column = 1
		} else {
			l.column++
		}
		l.offset++
	}
	return position{l.line, l.column}
}

type parser struct {
	limits   Options
	document *document
	stack    []*node
	depth    int
	elements int
	skipping int
	sheet    *strings.Builder
	sheetAt  position
	seen     map[xml.Name]struct{}
	lax      bool
}

func parse(input []byte, limits Options) (*document, error) {
	p := &parser{limits: limits, document: &document{maxRemovals: limits.MaxReportedRemovals}, seen: map[xml.Name]struct{}{}}
	decoder := xml.NewDecoder(bytes.NewReader(input))
	where := locator{input: input, line: 1, column: 1}
	for {
		offset := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
		}
		if err := p.take(token, where.at(int(offset))); err != nil {
			return nil, err
		}
	}
	if p.document.root == nil {
		return nil, ErrNotSVG
	}
	if len(p.stack) > 0 {
		return nil, malformed("unclosed element")
	}
	return p.document, nil
}

func (p *parser) take(token xml.Token, at position) error {
	switch t := token.(type) {
	case xml.StartElement:
		return p.open(t, at)
	case xml.EndElement:
		p.close()
	case xml.CharData:
		return p.text(t, at)
	case xml.ProcInst:
		p.instruction(t, at)
	case xml.Directive:
		return p.directive(t, at)
	}
	return nil
}

func (p *parser) open(t xml.StartElement, at position) error {
	p.elements++
	p.depth++
	if p.elements > p.limits.MaxElements {
		return tooComplex("more than %d elements", p.limits.MaxElements)
	}
	if p.depth > p.limits.MaxDepth {
		return tooComplex("elements nested deeper than %d", p.limits.MaxDepth)
	}
	isRaster := p.limits.AllowRasterImages && t.Name.Local == rasterElement && p.isSVG(t.Name.Space)
	if err := p.inspect(t.Attr, isRaster); err != nil {
		return err
	}
	if p.skipping > 0 {
		p.skipping++
		return nil
	}
	isRoot := p.document.root == nil
	if isRoot {
		p.lax = p.limits.AcceptMissingNamespace && t.Name.Space == ""
	}
	switch {
	case isRoot && (!p.isSVG(t.Name.Space) || t.Name.Local != "svg"):
		return ErrNotSVG
	case !isRoot && len(p.stack) == 0:
		return malformed("more than one root element")
	case !p.isSVG(t.Name.Space):
		p.document.drop(KindElement, t.Name.Local, ReasonForeignNamespace, at)
		p.skipping = 1
		return nil
	case !isRoot && textOnlyElements[p.stack[len(p.stack)-1].name]:
		p.document.drop(KindElement, t.Name.Local, ReasonNotAllowed, at)
		p.skipping = 1
		return nil
	case t.Name.Local == "style":
		p.openStyle(t.Attr, at)
		return nil
	case !allowedElements[t.Name.Local] && t.Name.Local != "a" && !isRaster:
		p.document.drop(KindElement, t.Name.Local, ReasonNotAllowed, at)
		p.skipping = 1
		return nil
	}
	name := t.Name.Local
	if name == "a" {
		name = p.linkStandIn()
	}
	n := &node{name: name, styledAs: t.Name.Local, at: at}
	if isRaster {
		kept, reason, err := p.raster(t.Attr)
		if err != nil {
			return err
		}
		if reason != "" {
			p.document.drop(KindElement, rasterElement, reason, at)
			p.skipping = 1
			return nil
		}
		n.pixels = kept.pixels
		p.classify(n, t.Attr)
		n.set(linkAttribute, kept.link)
	} else {
		p.classify(n, t.Attr)
	}
	if isRoot {
		p.document.root = n
	} else {
		parent := p.stack[len(p.stack)-1]
		parent.children = append(parent.children, child{element: n})
	}
	p.stack = append(p.stack, n)
	return nil
}

func (p *parser) linkStandIn() string {
	switch p.stack[len(p.stack)-1].name {
	case "text", "tspan", "textPath":
		return "tspan"
	}
	return "g"
}

func (p *parser) isSVG(space string) bool {
	return space == svgNamespace || p.lax && space == ""
}

func (p *parser) isLink(name xml.Name) bool {
	if name.Local != "href" {
		return false
	}
	return name.Space == "" || name.Space == xlinkNamespace || p.lax && name.Space == undeclaredXlink
}

func (p *parser) inspect(attrs []xml.Attr, isRaster bool) error {
	clear(p.seen)
	for _, a := range attrs {
		measuredByImageLimit := isRaster && p.isLink(a.Name)
		if len(a.Value) > p.limits.MaxAttributeBytes && !measuredByImageLimit {
			return tooComplex("attribute longer than %d bytes", p.limits.MaxAttributeBytes)
		}
		if _, twice := p.seen[a.Name]; twice {
			return malformed("duplicate attribute " + label(a.Name.Local))
		}
		p.seen[a.Name] = struct{}{}
	}
	return nil
}

func (p *parser) openStyle(attrs []xml.Attr, at position) {
	p.skipping = 1
	for _, a := range attrs {
		if a.Name.Space != "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(a.Value))
		unsupportedType := a.Name.Local == "type" && value != "" && value != "text/css"
		unsupportedMedia := a.Name.Local == "media" && value != "" && value != "all" && value != "screen"
		if unsupportedType || unsupportedMedia {
			p.document.drop(KindElement, "style", ReasonUnsupportedStyle, at)
			return
		}
	}
	p.sheet = &strings.Builder{}
	p.sheetAt = at
}

func (p *parser) classify(n *node, attrs []xml.Attr) {
	for _, a := range attrs {
		space, local := a.Name.Space, a.Name.Local
		isLink := p.isLink(a.Name)
		switch {
		case space == "xmlns", space == "" && local == "xmlns":
		case isLink && !linkElements[n.name] && n.pixels == 0:
			p.document.drop(KindAttribute, "href", ReasonNotAllowed, n.at)
		case isLink:
			if _, taken := n.attr(linkAttribute); !taken || space == "" {
				n.set(linkAttribute, a.Value)
			}
		case space == xmlNamespace && local == "space":
			n.set(spaceAttribute, a.Value)
		case space != "":
			p.document.drop(KindAttribute, local, ReasonForeignNamespace, n.at)
		case local == "class":
			n.classes = strings.Fields(a.Value)
		case local == "style":
			n.style = a.Value
		default:
			if _, allowed := attributeKinds[local]; !allowed {
				p.document.drop(KindAttribute, local, ReasonNotAllowed, n.at)
				continue
			}
			n.attrs = append(n.attrs, attribute{local, a.Value})
		}
	}
}

func (p *parser) close() {
	p.depth--
	if p.skipping == 0 {
		p.stack = p.stack[:len(p.stack)-1]
		return
	}
	p.skipping--
	if p.skipping == 0 && p.sheet != nil {
		p.document.sheets = append(p.document.sheets, styleSheet{p.sheetAt, p.sheet.String()})
		p.sheet = nil
	}
}

func (p *parser) text(t xml.CharData, at position) error {
	blank := len(bytes.TrimSpace(t)) == 0
	switch {
	case len(t) == 0:
	case p.skipping == 1 && p.sheet != nil:
		p.sheet.Write(t)
	case p.skipping > 0:
	case len(p.stack) == 0 && !blank:
		return malformed("text outside the root element")
	case len(p.stack) == 0:
	default:
		parent := p.stack[len(p.stack)-1]
		if !blank && !textElements[parent.name] {
			p.document.drop(KindText, parent.name, ReasonNotAllowed, at)
			return nil
		}
		parent.children = append(parent.children, child{text: string(t)})
	}
	return nil
}

func (p *parser) instruction(t xml.ProcInst, at position) {
	if p.skipping > 0 || t.Target == "xml" && p.document.root == nil {
		return
	}
	p.document.drop(KindInstruction, t.Target, ReasonNotAllowed, at)
}

func (p *parser) directive(t xml.Directive, at position) error {
	if p.document.root != nil || !bytes.HasPrefix(bytes.TrimSpace(t), []byte("DOCTYPE")) {
		return malformed("unexpected declaration")
	}
	if bytes.IndexByte(t, '[') >= 0 {
		return ErrEntities
	}
	p.document.drop(KindDoctype, "DOCTYPE", ReasonNotAllowed, at)
	return nil
}
