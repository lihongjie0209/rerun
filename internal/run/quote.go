package run

import "unicode"

func quote(s string) string {
	if s == "" {
		return "''"
	}
	if isSafe(s) {
		return s
	}
	return "'" + replaceQuotes(s) + "'"
}

func replaceQuotes(s string) string {
	// POSIX: 'foo'"'"'bar'
	out := make([]byte, 0, len(s)+8)
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' {
			out = append(out, '\'', '"', '\'', '"', '\'')
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}

func isSafe(s string) bool {
	for _, r := range s {
		if !safeRune(r) {
			return false
		}
	}
	return true
}

func safeRune(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return true
	}
	switch r {
	case '_', '-', '.', '/', ':', '=', '+', '@':
		return true
	default:
		return false
	}
}
