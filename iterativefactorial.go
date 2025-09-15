package piscine

func IterativeFactorial(nb int) int {
	result := 1
	if nb < 0 {
		return 0
	}
	for i := 1; i <= nb; i++ {
		if result > 9223372036854775807/i {
			return 0
		}
		result = result * i
	}
	return result
}
