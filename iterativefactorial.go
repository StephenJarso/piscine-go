package piscine

func IterativeFactorial(nb int) int {
	result := 0
	if nb < 0 {
		return 0
	}
	for i := 0; i <= nb; i++ {
		result = nb * (nb - i)
	}
	return result
}
