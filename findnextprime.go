package piscine

func FindNextPrime(nb int) int {
	if nb <= 1 {
		return 2
	}
	if IsPrime(nb) == true {
		return nb
	}
	for {
		nb++
		if IsPrime(nb) == true {
			return nb
		}
	}
	return 0
}
