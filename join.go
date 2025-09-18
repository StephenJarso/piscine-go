package piscine

func Join(strs []string, sep string) string {
	var result string
	length := len(strs)
	for i := 0; i < length-1; i++ {
		strs[i] = strs[i] + sep
		result = result + strs[i]
	}
	return result
}
