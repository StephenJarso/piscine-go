package piscine

func Join(strs []string, sep string) string {
	var result string
	length := len(strs)
	for i := 0; i < length; i++ {
		result = result + strs[i]
		if i < length-1 {
			result += sep
		}
	}
	return result
}
