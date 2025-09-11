package piscine

func Atoi(s string) int {
	result := 0
	start := 0
	 if len(s) == 0 {
		 return 0
	 }
	if s[0] == '-' || s[0] == '+' {
		start = 1
	}
	for i := start; i < len(s); i++ {
		if s[0] == '-'{
			return -Atoi(s[1:])
		}
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		result = result*10 + int(s[i]-'0')
	}
	return result
}
