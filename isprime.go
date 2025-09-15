package piscine

func IsPrime(nb int) bool {
	if nb == 1 {
		return false
	}
	if nb/1 == nb && nb/nb == 1 && nb > 1 {
		return true
	}
	return false
}
