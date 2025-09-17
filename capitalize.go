package piscine

func Capitalize(s string) string {
result := []rune(s)
	for i, char := range s {
		if (i == 0 && (char <= 'z' && char >= 'a')) {
			result[i] = char-32
		}
		if char == ' ' {
			next := result[i+1]
			if  next <= 'z' && next >= 'a' {
			result[i+1] = next-32
		}
		}
		if (char > 'Z' || char < 'A') && (char > '9' || char < '0') && (char > 'z' || char < 'a') && i+1 < len(result) {
			next := result[i+1]
			if (next <= 'z' && next >= 'a') {
			result[i+1] = next-32
		}
		}
		if char >= 'A' && char <= 'Z' && i != 0 {
			pre:= result[i-1]
			if pre != ' ' && !((char > 'Z' || char < 'A') && (char > '9' || char < '0') && (char > 'z' || char < 'a') && i+1 < len(result)){
				result[i] = char + 32
			}
		}
		

	}
 return string(result)
}
