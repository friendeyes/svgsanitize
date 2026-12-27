// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

package svgsanitize

import "strings"

type declaration struct {
	property  string
	value     string
	important bool
}

type styleRule struct {
	selectors    []string
	declarations []declaration
}

func parseDeclarations(block string) []declaration {
	block = stripComments(block)
	if strings.TrimSpace(block) == "" {
		return nil
	}
	declarations := make([]declaration, 0, strings.Count(block, ";")+1)
	for block != "" {
		piece := block
		if end := indexOutsideQuotes(block, ";", true); end >= 0 {
			piece, block = block[:end], block[end+1:]
		} else {
			block = ""
		}
		name, value, _ := strings.Cut(piece, ":")
		name = strings.ToLower(strings.TrimSpace(name))
		value = strings.TrimSpace(value)
		if name == "" && value == "" {
			continue
		}
		important := false
		if bang := strings.LastIndexByte(value, '!'); bang >= 0 && strings.EqualFold(strings.TrimSpace(value[bang+1:]), "important") {
			value, important = strings.TrimSpace(value[:bang]), true
		}
		declarations = append(declarations, declaration{name, value, important})
	}
	return declarations
}

func parseStyleSheet(text string) (rules []styleRule, skipped []string) {
	text = stripComments(text)
	for {
		text = strings.TrimLeft(text, " \t\r\n")
		if rest, found := strings.CutPrefix(text, "<!--"); found {
			text = rest
			continue
		}
		if rest, found := strings.CutPrefix(text, "-->"); found {
			text = rest
			continue
		}
		if text == "" {
			return rules, skipped
		}
		isAtRule := text[0] == '@'
		end := indexOutsideQuotes(text, "{;", false)
		switch {
		case end < 0:
			return rules, append(skipped, atRuleName(text, isAtRule))
		case isAtRule && text[end] == ';':
			skipped = append(skipped, atRuleName(text, true))
			text = text[end+1:]
		case isAtRule:
			skipped = append(skipped, atRuleName(text, true))
			_, text = block(text[end+1:])
		case text[end] == ';':
			skipped = append(skipped, strings.TrimSpace(text[:end]))
			text = text[end+1:]
		default:
			var body string
			selectors := strings.Split(text[:end], ",")
			body, text = block(text[end+1:])
			rules = append(rules, styleRule{selectors, parseDeclarations(body)})
		}
	}
}

func atRuleName(text string, isAtRule bool) string {
	if !isAtRule {
		return strings.TrimSpace(text)
	}
	end := 1
	for end < len(text) && isWordByte(text[end]) {
		end++
	}
	return text[:end]
}

func block(text string) (body, rest string) {
	depth := 1
	var quote byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return text[:i], text[i+1:]
			}
		}
	}
	return text, ""
}

func indexOutsideQuotes(text, targets string, outsideParentheses bool) int {
	var quote byte
	parentheses := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' && outsideParentheses:
			parentheses++
		case c == ')' && outsideParentheses && parentheses > 0:
			parentheses--
		case parentheses == 0 && strings.IndexByte(targets, c) >= 0:
			return i
		}
	}
	return -1
}

func stripComments(text string) string {
	if !strings.Contains(text, "/*") {
		return text
	}
	var out strings.Builder
	for {
		start := strings.Index(text, "/*")
		if start < 0 {
			out.WriteString(text)
			break
		}
		out.WriteString(text[:start])
		out.WriteByte(' ')
		end := strings.Index(text[start+2:], "*/")
		if end < 0 {
			break
		}
		text = text[start+2+end+2:]
	}
	return out.String()
}
