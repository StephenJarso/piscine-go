package piscine

func Capitalize(s string) string {
	result := []rune(s)
	newWord := true

	for i, char := range result {
		if char >= 'A' && char <= 'Z' {
			if !newWord {
				result[i] = char + 32
			}
			newWord = false
		} else if char >= 'a' && char <= 'z' {
			if newWord {
				result[i] = char - 32
			}
			newWord = false
		} else if char >= '0' && char <= '9' {
			newWord = false
		} else {
			newWord = true
		}
	}

	return string(result)
}
