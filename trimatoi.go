package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	foundDigit := false
	for _, char := range s {
		if char == '-' && !foundDigit {
			sign = -1
		}
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
			foundDigit = true
		}
	}
	if !foundDigit {
		return 0
	}
	return sign * result
}
