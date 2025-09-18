package piscine

func Split(s, sep string) []string {
	var result []string
	runesS := []rune(s)
	runesSep := []rune(sep)
	sepLen := len(runesSep)
	word := ""
	for i := 0; i < len(runesS); {
		if sepLen > 0 && i+sepLen <= len(runesS) && string(runesS[i:i+sepLen]) == string(runesSep) {
			result = append(result, word)
			word = ""
			i += sepLen
		} else {
			word += string(runesS[i])
			i++
		}
	}
	result = append(result, word)
	return result
}
