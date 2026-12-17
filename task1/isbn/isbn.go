// Package isbn validates ISBN-10 numbers.
package isbn

// Clean removes hyphens and spaces from s.
func Clean(s string) string {
	result := ""
	for _, r := range s {
		if r != '-' && r != ' ' {
			result += string(r)
		}
	}
	return result
}

func digitValue(c byte) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	return 0, false
}

// Valid10 reports whether s is a valid ISBN-10.
func Valid10(s string) bool {
	s = Clean(s)
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 10; i++ {
		v, ok := digitValue(s[i])
		if i == 9 && (s[i] == 'X' || s[i] == 'x') {
			v, ok = 10, true
		}
		if !ok {
			return false
		}
		sum += (10 - i) * v
	}
	return sum%11 == 0
}

// CheckDigit returns the check character for the first 9 digits of an ISBN-10.
// It returns false if the input is not exactly 9 digits.
func CheckDigit(first9 string) (byte, bool) {
	s := Clean(first9)
	if len(s) != 9 {
		return 0, false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		v, ok := digitValue(s[i])
		if !ok {
			return 0, false
		}
		sum += (10 - i) * v
	}
	check := (11 - sum%11) % 11
	if check == 10 {
		return 'X', true
	}
	return byte('0' + check), true
}
