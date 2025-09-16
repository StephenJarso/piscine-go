package piscine

func Index(s string, toFind string) int {
	for index, char := range s {
		if char == rune(toFind[0]) {
			return index
		}
	}
	return -1
}
