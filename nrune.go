package piscine

func NRune(s string, n int) rune {
	for index, char := range s {
		if index == n {
			index == index - 1
			return char
		}
	}
	return 0
}
