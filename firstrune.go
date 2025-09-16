package piscine

func FirstRune(s string) rune {
	for index, char := range s {
		if index == 0 {
			return char
		}
	}
	return 0
}
