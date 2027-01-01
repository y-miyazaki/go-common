package utils // nolint:revive

import "strconv"

// float64Bits is the bit size used to recognize numbers.
const float64Bits = 64

// EscapeCSVFormula prefixes a value that a spreadsheet would run as a formula with a single quote.
// Such a value starts with =, +, -, @, a tab, or a line break. A lone "-" and numbers stay as they are.
func EscapeCSVFormula(value string) string {
	if value == "" || value == "-" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r', '\n':
		if _, err := strconv.ParseFloat(value, float64Bits); err == nil {
			return value
		}
		return "'" + value
	default:
		return value
	}
}
