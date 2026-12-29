// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import "strings"

const (
	unmeasured = iota
	measuring
	measured
)

const (
	inheritedFill = iota
	inheritedStroke
	inheritedMarkerStart
	inheritedMarkerMid
	inheritedMarkerEnd
	inheritedCount
)

var inheritedNames = [inheritedCount]string{"fill", "stroke", "marker-start", "marker-mid", "marker-end"}

type measure struct {
	state      uint8
	contextual bool
	rendered   int
	pixels     int
	depth      int
	open       [inheritedCount]int
}

type inheritance struct {
	ids   []string
	above *inheritance
	measure
}

type inherited [inheritedCount]*inheritance

func (d *document) identify() map[string]*node {
	ids := map[string]*node{}
	var visit func(n *node)
	visit = func(n *node) {
		for i, a := range n.attrs {
			if a.name != "id" {
				continue
			}
			if _, taken := ids[a.value]; taken {
				d.drop(KindAttribute, "id", ReasonDuplicateID, n.at)
				n.attrs = append(n.attrs[:i], n.attrs[i+1:]...)
			} else {
				ids[a.value] = n
			}
			break
		}
		for _, c := range n.children {
			if c.element != nil {
				visit(c.element)
			}
		}
	}
	visit(d.root)
	return ids
}

func localTargets(value string) []string {
	var ids []string
	for {
		start := strings.Index(value, "url(#")
		if start < 0 {
			return ids
		}
		value = value[start+len("url(#"):]
		end := strings.IndexByte(value, ')')
		if end < 0 {
			return ids
		}
		ids = append(ids, value[:end])
		value = value[end:]
	}
}

func replacesInherited(value string, ids []string) bool {
	value = strings.TrimSpace(value)
	if len(ids) > 0 {
		return len(ids) == 1 && value == "url(#"+ids[0]+")"
	}
	isShortHex := (len(value) == 4 || len(value) == 7) && hexDigits(value[1:]) == len(value)-1 && value[0] == '#'
	return value == "none" || value == "currentColor" || isShortHex
}

func (n *node) inherit(from *inherited, contextual bool) {
	n.inherited = from
	for i, name := range inheritedNames {
		value, set := n.attr(name)
		if !set {
			continue
		}
		if i <= inheritedStroke && strings.Contains(strings.ToLower(value), "context-") {
			contextual = true
		}
		ids := localTargets(value)
		replaces := replacesInherited(value, ids)
		if replaces {
			n.replaces |= 1 << i
		}
		if len(ids) == 0 && (!replaces || from[i] == nil) {
			continue
		}
		if n.inherited == from {
			own := *from
			n.inherited = &own
		}
		above := from[i]
		if replaces {
			above = nil
		}
		n.inherited[i] = nil
		if len(ids) > 0 {
			n.inherited[i] = &inheritance{ids: ids, above: above}
		}
	}
	n.contextual = contextual
	for _, c := range n.children {
		if c.element != nil {
			c.element.inherit(n.inherited, contextual)
		}
	}
}

func (n *node) vertices() int {
	data := ""
	switch n.name {
	case "line":
		return 2
	case "path":
		data, _ = n.attr("d")
	default:
		data, _ = n.attr("points")
	}
	count, inNumber := 0, false
	for i := 0; i < len(data); i++ {
		c := data[i]
		isDigit := '0' <= c && c <= '9'
		if isDigit && !inNumber || 'a' <= c|0x20 && c|0x20 <= 'z' {
			count++
		}
		inNumber = isDigit
	}
	return count
}

func (n *node) weights() [inheritedCount]int {
	var weights [inheritedCount]int
	if paintedElements[n.name] {
		weights[inheritedFill], weights[inheritedStroke] = 1, 1
	}
	if markedElements[n.name] {
		weights[inheritedMarkerStart], weights[inheritedMarkerEnd] = 1, 1
		weights[inheritedMarkerMid] = n.vertices()
	}
	return weights
}

type referenceCheck struct {
	ids    map[string]*node
	limits Options
}

func checkReferences(root *node, ids map[string]*node, limits Options) error {
	root.inherit(&inherited{}, false)
	check := referenceCheck{ids, limits}
	return check.measure(root)
}

func (c *referenceCheck) measure(n *node) error {
	switch n.measure.state {
	case measuring:
		return tooComplex("an element refers to itself")
	case measured:
		return nil
	}
	n.measure.state = measuring
	m := measure{state: measured, contextual: n.contextual, rendered: 1, pixels: n.pixels}
	for _, child := range n.children {
		if child.element == nil {
			continue
		}
		if err := c.follow(&m, child.element, 0); err != nil {
			return err
		}
		for i, open := range child.element.measure.open {
			m.open[i] = c.sum(m.open[i], open)
		}
	}
	var used *node
	for _, a := range n.attrs {
		isInherited := kindOf(a.name) == kindPaint || strings.HasPrefix(a.name, "marker-")
		isRasterLink := n.pixels > 0 && a.name == linkAttribute
		if isInherited || isRasterLink || kindOf(a.name) != kindReference && kindOf(a.name) != kindLocalURL {
			continue
		}
		for _, id := range localTargets(a.value) {
			if err := c.follow(&m, c.ids[id], 1); err != nil {
				return err
			}
		}
		if a.name != linkAttribute {
			continue
		}
		target := c.ids[a.value[1:]]
		if err := c.follow(&m, target, 1); err != nil {
			return err
		}
		if n.name == "use" {
			used = target
		}
	}
	if err := c.drawInherited(&m, n, used); err != nil {
		return err
	}
	if m.depth > c.limits.MaxReferenceDepth {
		return tooComplex("references chained deeper than %d", c.limits.MaxReferenceDepth)
	}
	n.measure = m
	return nil
}

func (c *referenceCheck) follow(m *measure, target *node, step int) error {
	if target == nil {
		return nil
	}
	if err := c.measure(target); err != nil {
		return err
	}
	m.depth = max(m.depth, target.measure.depth+step)
	m.contextual = m.contextual || target.measure.contextual
	return c.charge(m, 1, target.measure.rendered, target.measure.pixels)
}

func (c *referenceCheck) drawInherited(m *measure, n *node, used *node) error {
	weights := n.weights()
	paints, paintPixels := 0, 0
	for i, own := range weights {
		times, behind := own, 0
		if used != nil && used.measure.open[i] > 0 {
			times = c.sum(times, used.measure.open[i])
			behind = used.measure.depth + 1
		}
		if n.replaces&(1<<i) == 0 {
			m.open[i] = c.sum(m.open[i], times)
		} else {
			m.open[i] = 0
		}
		chain := n.inherited[i]
		if chain == nil || times == 0 {
			continue
		}
		if err := c.weigh(chain); err != nil {
			return err
		}
		m.depth = max(m.depth, chain.depth+1+behind)
		if err := c.charge(m, times, chain.rendered, chain.pixels); err != nil {
			return err
		}
		if i <= inheritedStroke {
			paints = c.sum(paints, chain.rendered)
			paintPixels = sumWithin(paintPixels, chain.pixels, c.limits.MaxImagePixels)
		} else if chain.contextual {
			if err := c.charge(m, c.sum(times, times), c.product(chain.rendered, paints), c.pixelsDrawnBy(chain.rendered, paintPixels)); err != nil {
				return err
			}
		}
	}
	if used != nil && used.measure.contextual {
		return c.charge(m, 2, c.product(used.measure.rendered, paints), c.pixelsDrawnBy(used.measure.rendered, paintPixels))
	}
	return nil
}

func (c *referenceCheck) weigh(chain *inheritance) error {
	if chain.state == measured {
		return nil
	}
	m := measure{state: measured}
	if chain.above != nil {
		if err := c.weigh(chain.above); err != nil {
			return err
		}
		m = chain.above.measure
	}
	for _, id := range chain.ids {
		if err := c.follow(&m, c.ids[id], 0); err != nil {
			return err
		}
	}
	chain.measure = m
	return nil
}

func (c *referenceCheck) charge(m *measure, times, rendered, pixels int) error {
	if rendered > 0 && times > (c.limits.MaxRenderedElements-m.rendered)/rendered {
		return tooComplex("references expand to more than %d elements", c.limits.MaxRenderedElements)
	}
	if pixels > 0 && times > (c.limits.MaxImagePixels-m.pixels)/pixels {
		return tooComplex("images draw more than %d pixels", c.limits.MaxImagePixels)
	}
	m.rendered += times * rendered
	m.pixels += times * pixels
	return nil
}

func (c *referenceCheck) sum(a, b int) int {
	return sumWithin(a, b, c.limits.MaxRenderedElements)
}

func (c *referenceCheck) product(a, b int) int {
	return productWithin(a, b, c.limits.MaxRenderedElements)
}

func (c *referenceCheck) pixelsDrawnBy(elements, pixels int) int {
	return productWithin(elements, pixels, c.limits.MaxImagePixels)
}

func sumWithin(a, b, limit int) int {
	if a > limit-b {
		return limit
	}
	return a + b
}

func productWithin(a, b, limit int) int {
	if b > 0 && a > limit/b {
		return limit
	}
	return a * b
}
