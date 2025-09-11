package piscine

func Atoi(s string) int {
	result := 0
	start := 0
	signCount := 0
	 if len(s) == 0 {
		 return 0
	 }
	 for start < len(s) && (s[start] == '-' ){
		 signCount++
		 start++
	 }
	 if signCount > 1 {
		 return 0
	 }
	 negative := false
	 if signCount == 1 {
		 negative = true
	 }
	 if s[0] == '-' || s[0] == '+' {
		start = 1
	 }
	 for i := start; i < len(s); i++ {
		 if s[i] < '0' || s[i] > '9' {
			 return 0
		 }
		 result = result*10 + int(s[i]-'0')
	 }
	 if negative {
		 result = -result
	 }
	return result
}
