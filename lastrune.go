package piscine

func LastRune(s string) rune {
	for index , char:= range s {
		if index == len(s)-1 {
			return char
		}
	}
	return 0
}
