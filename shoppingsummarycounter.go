package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	counts := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		ch := str[i]

		if ch != ' ' {
			word += string(ch)
		} else {
			if word != "" {
				counts[word]++
				word = ""
			}
		}
	}

	if word != "" {
		counts[word]++
	}

	return counts
}
