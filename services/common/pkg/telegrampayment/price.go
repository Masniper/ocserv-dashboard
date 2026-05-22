package telegrampayment

import (
	"strconv"
	"strings"
	"unicode"
)

// NormalizePriceDigits keeps only ASCII digits from admin input (strips dots, commas, spaces, Persian digits).
func NormalizePriceDigits(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= '۰' && r <= '۹':
			b.WriteRune(r - '۰' + '0')
		case unicode.IsDigit(r):
			// other digit scripts
			if d := string(r); len(d) == 1 {
				if v, err := strconv.ParseUint(d, 10, 64); err == nil {
					b.WriteString(strconv.FormatUint(v, 10))
				}
			}
		}
	}
	return b.String()
}

// FormatPackagePrice builds display text for notifications.
// When discountDigits is set and differs from listDigits: "sale → list تومان" (sale first).
func FormatPackagePrice(listDigits, discountDigits string) string {
	list := NormalizePriceDigits(listDigits)
	sale := NormalizePriceDigits(discountDigits)
	if list == "" && sale == "" {
		return ""
	}
	if sale != "" && list != "" && sale != list {
		return formatGrouped(sale) + " → " + formatGrouped(list) + " تومان"
	}
	if sale != "" {
		return formatGrouped(sale) + " تومان"
	}
	return formatGrouped(list) + " تومان"
}

func formatGrouped(digits string) string {
	if digits == "" {
		return ""
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return digits
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	if s != "" {
		parts = append([]string{s}, parts...)
	}
	return strings.Join(parts, ".")
}
