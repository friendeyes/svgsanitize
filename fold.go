// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import (
	"slices"
	"strings"
)

const (
	rankImportant    = uint64(1) << 62
	rankInline       = uint64(1) << 61
	specificityShift = 59
)

const (
	specificityElement = uint64(iota + 1)
	specificityClass
	specificityID
)

type winner struct {
	property int
	value    string
	rank     uint64
}

type styleIndex struct {
	universal []winner
	byElement map[string][]winner
	byClass   map[string][]winner
	byID      map[string][]winner
}

func (d *document) styleIndex(limits Options) (*styleIndex, error) {
	if len(d.sheets) == 0 {
		return nil, nil
	}
	index := &styleIndex{
		byElement: map[string][]winner{},
		byClass:   map[string][]winner{},
		byID:      map[string][]winner{},
	}
	selectors := 0
	hasRules := false
	order := uint64(0)
	perProperty := make([]winner, len(properties))
	var declared []winner
	for _, sheet := range d.sheets {
		rules, skipped := parseStyleSheet(sheet.text)
		for _, name := range skipped {
			d.drop(KindRule, name, ReasonUnsupportedStyle, sheet.at)
		}
		for _, rule := range rules {
			selectors += len(rule.selectors)
			if selectors > limits.MaxSelectors {
				return nil, tooComplex("more than %d style selectors", limits.MaxSelectors)
			}
			clear(perProperty)
			for _, declaration := range rule.declarations {
				if len(declaration.value) > limits.MaxAttributeBytes {
					return nil, tooComplex("style value longer than %d bytes", limits.MaxAttributeBytes)
				}
				property, value, reason, ok := cleanDeclaration(declaration)
				if !ok {
					d.drop(KindDeclaration, declaration.property, reason, sheet.at)
					continue
				}
				order++
				rank := order
				if declaration.important {
					rank |= rankImportant
				}
				if rank > perProperty[property].rank {
					perProperty[property] = winner{property, value, rank}
				}
			}
			declared = declared[:0]
			for _, kept := range perProperty {
				if kept.rank != 0 {
					declared = append(declared, kept)
				}
			}
			for _, selector := range rule.selectors {
				selector = strings.TrimSpace(selector)
				if !index.add(selector, declared) {
					d.drop(KindRule, selector, ReasonUnsupportedStyle, sheet.at)
				} else if len(declared) > 0 {
					hasRules = true
				}
			}
		}
	}
	if !hasRules {
		return nil, nil
	}
	return index, nil
}

func (x *styleIndex) add(selector string, declared []winner) bool {
	if selector == "*" {
		x.universal = merge(x.universal, declared, 0)
		return true
	}
	table, name, specificity := x.byElement, selector, specificityElement
	switch {
	case strings.HasPrefix(selector, "."):
		table, name, specificity = x.byClass, selector[1:], specificityClass
	case strings.HasPrefix(selector, "#"):
		table, name, specificity = x.byID, selector[1:], specificityID
	}
	if !validSelectorName(name) {
		return false
	}
	table[name] = merge(table[name], declared, specificity)
	return true
}

func merge(winners, declared []winner, specificity uint64) []winner {
	merged := make([]winner, 0, len(winners)+len(declared))
	next := 0
	for _, candidate := range declared {
		candidate.rank |= specificity << specificityShift
		for next < len(winners) && winners[next].property < candidate.property {
			merged = append(merged, winners[next])
			next++
		}
		if next < len(winners) && winners[next].property == candidate.property {
			if winners[next].rank > candidate.rank {
				candidate = winners[next]
			}
			next++
		}
		merged = append(merged, candidate)
	}
	return append(merged, winners[next:]...)
}

func cleanDeclaration(d declaration) (int, string, Reason, bool) {
	property, known := propertyIndex[d.property]
	if !known {
		return 0, "", ReasonUnsupportedStyle, false
	}
	value, reason, ok := cleanValue(properties[property].kind, d.value)
	if ok && strings.TrimSpace(value) == "" {
		return 0, "", ReasonUnsupportedStyle, false
	}
	return property, value, reason, ok
}

type styled struct {
	value string
	rank  uint64
	set   bool
}

type folder struct {
	document *document
	index    *styleIndex
	best     []styled
	added    int
	limit    int
}

func (d *document) fold(index *styleIndex, limit int) error {
	f := &folder{document: d, index: index, limit: limit}
	return f.visit(d.root)
}

func (f *folder) visit(n *node) error {
	f.clean(n)
	if f.index != nil || n.style != "" {
		f.cascade(n)
	}
	if f.added > f.limit {
		return tooLong(f.limit)
	}
	n.classes, n.style = "", ""
	for _, c := range n.children {
		if c.element == nil {
			continue
		}
		if err := f.visit(c.element); err != nil {
			return err
		}
	}
	return nil
}

func (f *folder) clean(n *node) {
	kept := n.attrs[:0]
	for _, a := range n.attrs {
		if n.pixels > 0 && a.name == linkAttribute {
			f.document.links = true
			kept = append(kept, a)
			continue
		}
		value, reason, ok := cleanValue(kindOf(a.name), a.value)
		if !ok {
			name := a.name
			if name == linkAttribute {
				name = "href"
			}
			f.document.drop(KindAttribute, name, reason, n.at)
			continue
		}
		if a.name == linkAttribute {
			f.document.links = true
		}
		kept = append(kept, attribute{a.name, value})
	}
	n.attrs = kept
}

func (f *folder) cascade(n *node) {
	if f.best == nil {
		f.best = make([]styled, len(properties))
	} else {
		clear(f.best)
	}
	if index := f.index; index != nil {
		f.consider(index.universal)
		f.consider(index.byElement[n.styledAs])
		if len(index.byClass) > 0 && n.classes != "" {
			classes := strings.Fields(n.classes)
			slices.Sort(classes)
			for _, class := range slices.Compact(classes) {
				f.consider(index.byClass[class])
			}
		}
		if id, has := n.attr("id"); has {
			f.consider(index.byID[id])
		}
	}
	for order, declaration := range parseDeclarations(n.style) {
		property, value, reason, ok := cleanDeclaration(declaration)
		if !ok {
			f.document.drop(KindDeclaration, declaration.property, reason, n.at)
			continue
		}
		rank := rankInline | uint64(order)
		if declaration.important {
			rank |= rankImportant
		}
		f.consider([]winner{{property, value, rank}})
	}
	for property, best := range f.best {
		if !best.set {
			continue
		}
		name := properties[property].name
		replaced, present := n.attr(name)
		f.added += len(best.value) - len(replaced)
		if !present {
			f.added += len(` =""`) + len(name)
		}
		n.set(name, best.value)
	}
}

func (f *folder) consider(winners []winner) {
	for _, w := range winners {
		if best := &f.best[w.property]; !best.set || w.rank > best.rank {
			*best = styled{w.value, w.rank, true}
		}
	}
}
