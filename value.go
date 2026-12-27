package svgsanitize

import (
	"strings"
	"unicode"
)

func cleanValue(kind valueKind, raw string) (string, Reason, bool) {
	switch kind {
	case kindText:
		return raw, "", true
	case kindID:
		return checked(strings.TrimSpace(raw), validID)
	case kindReference:
		return cleanReference(raw)
	case kindSpace:
		return checked(raw, func(value string) bool { return value == "default" || value == "preserve" })
	}
	raw = fallbackOfVariables(raw)
	switch kind {
	case kindTransform:
		return cleanFunctional(raw, transformFunctions, false)
	case kindColor:
		return cleanFunctional(raw, colorFunctions, false)
	case kindPaint:
		return cleanFunctional(raw, colorFunctions, true)
	case kindLocalURL:
		return cleanFunctional(raw, nil, true)
	case kindFontFamily:
		return checked(raw, isFontFamily)
	}
	return checked(raw, isPlain)
}

func fallbackOfVariables(value string) string {
	for {
		call := strings.TrimSpace(value)
		if len(call) < len("var()") || !strings.EqualFold(call[:len("var(")], "var(") || call[len(call)-1] != ')' {
			return value
		}
		arguments := call[len("var(") : len(call)-1]
		comma := indexOutsideQuotes(arguments, ",", true)
		if comma < 0 || !strings.HasPrefix(strings.TrimSpace(arguments[:comma]), "--") {
			return value
		}
		value = strings.TrimSpace(arguments[comma+1:])
	}
}

func checked(value string, valid func(string) bool) (string, Reason, bool) {
	if !valid(value) {
		return "", ReasonUnsafeValue, false
	}
	return value, "", true
}

func cleanReference(raw string) (string, Reason, bool) {
	value := strings.TrimSpace(raw)
	if !strings.HasPrefix(value, "#") {
		return "", ReasonExternalReference, false
	}
	if !validID(value[1:]) {
		return "", ReasonUnsafeValue, false
	}
	return value, "", true
}

func cleanFunctional(raw string, functions map[string]bool, urlAllowed bool) (string, Reason, bool) {
	out := make([]byte, 0, len(raw))
	word := 0
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '(':
			name := strings.ToLower(string(out[word:]))
			length := strings.IndexByte(raw[i:], ')')
			if length < 0 {
				return "", ReasonUnsafeValue, false
			}
			inner := raw[i+1 : i+length]
			i += length
			if name == "url" {
				id, reason, ok := localTarget(inner)
				if !ok {
					return "", reason, false
				}
				if !urlAllowed {
					return "", ReasonUnsafeValue, false
				}
				out = append(out[:word], "url(#"...)
				out = append(out, id...)
				out = append(out, ')')
			} else {
				if !functions[name] || !isArguments(inner) {
					return "", ReasonUnsafeValue, false
				}
				out = append(out, '(')
				out = append(out, inner...)
				out = append(out, ')')
			}
			word = len(out)
		case isWordByte(c):
			out = append(out, c)
		case isSeparatorByte(c):
			out = append(out, c)
			word = len(out)
		default:
			return "", ReasonUnsafeValue, false
		}
	}
	return string(out), "", true
}

func localTarget(inner string) (string, Reason, bool) {
	target := strings.TrimSpace(inner)
	if len(target) >= 2 && (target[0] == '"' || target[0] == '\'') && target[len(target)-1] == target[0] {
		target = strings.TrimSpace(target[1 : len(target)-1])
	}
	if !strings.HasPrefix(target, "#") {
		return "", ReasonExternalReference, false
	}
	if !validID(target[1:]) {
		return "", ReasonUnsafeValue, false
	}
	return target[1:], "", true
}

func isWordByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_'
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isSeparatorByte(c byte) bool {
	return isSpaceByte(c) || c == '.' || c == ',' || c == '+' || c == '%' || c == '#' || c == '/'
}

func isArguments(inner string) bool {
	for i := 0; i < len(inner); i++ {
		if c := inner[i]; !isWordByte(c) && (!isSeparatorByte(c) || c == '#') {
			return false
		}
	}
	return true
}

func isPlain(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !isWordByte(c) && !isSpaceByte(c) && c != '.' && c != ',' && c != '+' && c != '%' {
			return false
		}
	}
	return true
}

func isFontFamily(value string) bool {
	for _, r := range value {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
		case r < 0x80 && isSpaceByte(byte(r)):
		case strings.ContainsRune(`,-_.'"`, r):
		default:
			return false
		}
	}
	return true
}

func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-.:", r) {
			return false
		}
	}
	return true
}

func validSelectorName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}
	return true
}
