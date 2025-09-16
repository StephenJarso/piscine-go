package piscine

func Compare(a, b string) int {
	lenA := len(a)
	lenB := len(b)
	if lenA == lenB {
		for i := 0; i < lenA; i++ {
			if a[i] != b[i] {
				return 0
			}
		}
		} else if lenA > lenB {
			if a[:lenB] == b {
				return 1
			}
			} else if lenA > lenB {
			if a[:lenB] != b {
				return -1
			}
			} else {
				return -1
			}
	return 0
}
