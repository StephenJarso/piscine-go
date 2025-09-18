package piscine

func BasicJoin(elems []string) string {
	length := len(elems)
	var result string
	for i := 0; i < length; i++ {
		result = result + elems[i]
	}
	return result
}
