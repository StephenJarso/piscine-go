package piscine

func IsPrintable(s string) bool {
	for _, char := range s {
		if char < 30 || char > 126 {
			return false
		}
	}
	return true
}
