package telegrampayment

import (
	"strings"
	"unicode"
)

// FormatMilliAccount normalizes a Milli account for display (e.g. 2020-9877-6626-4701).
// Keeps explicit separators when present; otherwise groups 16 digits as 4-4-4-4.
func FormatMilliAccount(account string) string {
	s := strings.TrimSpace(account)
	if s == "" {
		return ""
	}
	if strings.ContainsAny(s, "-–— ") {
		return normalizeMilliSeparators(s)
	}
	var digits strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if len(d) == 16 {
		return d[0:4] + "-" + d[4:8] + "-" + d[8:12] + "-" + d[12:16]
	}
	return s
}

func normalizeMilliSeparators(s string) string {
	var parts []string
	var cur strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			cur.WriteRune(r)
			continue
		}
		if cur.Len() > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	if len(parts) >= 4 {
		return strings.Join(parts, "-")
	}
	return strings.TrimSpace(s)
}
