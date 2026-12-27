package svgsanitize

import "strings"

const (
	unmeasured = iota
	measuring
	measured
)

type measure struct {
	state    uint8
	rendered int
	depth    int
}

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

func (n *node) references() []string {
	var ids []string
	for _, a := range n.attrs {
		switch kindOf(a.name) {
		case kindReference:
			ids = append(ids, a.value[1:])
		case kindPaint, kindLocalURL:
			rest := a.value
			for {
				start := strings.Index(rest, "url(#")
				if start < 0 {
					break
				}
				rest = rest[start+len("url(#"):]
				end := strings.IndexByte(rest, ')')
				if end < 0 {
					break
				}
				ids = append(ids, rest[:end])
				rest = rest[end:]
			}
		}
	}
	return ids
}

type referenceCheck struct {
	ids    map[string]*node
	limits Options
}

func checkReferences(root *node, ids map[string]*node, limits Options) error {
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
	rendered, depth := 1, 0
	for _, child := range n.children {
		if child.element == nil {
			continue
		}
		if err := c.measure(child.element); err != nil {
			return err
		}
		rendered += child.element.measure.rendered
		depth = max(depth, child.element.measure.depth)
		if rendered > c.limits.MaxRenderedElements {
			return c.tooManyRendered()
		}
	}
	for _, id := range n.references() {
		target := c.ids[id]
		if target == nil {
			continue
		}
		if err := c.measure(target); err != nil {
			return err
		}
		rendered += target.measure.rendered
		depth = max(depth, target.measure.depth+1)
		if rendered > c.limits.MaxRenderedElements {
			return c.tooManyRendered()
		}
	}
	if depth > c.limits.MaxReferenceDepth {
		return tooComplex("references chained deeper than %d", c.limits.MaxReferenceDepth)
	}
	n.measure = measure{measured, rendered, depth}
	return nil
}

func (c *referenceCheck) tooManyRendered() error {
	return tooComplex("references expand to more than %d elements", c.limits.MaxRenderedElements)
}
