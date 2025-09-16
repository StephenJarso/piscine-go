package piscine

func NRune(s string, n int) rune {
	count := 1
	for _, char := range s {
		if count == n {
			return char
		}
		count++
	}
	return 0
}
