package piscine

func Unmatch(elems []int) int {
	counts := make(map[int]int)

	for _, el := range elems {
		counts[el]++
	}

	for k, v := range counts {
		if v%2 != 0 {
			return k
		}
	}
	return -1
}
