package piscine

// import (
// 	"github.com/01-edu/z01"
// )

func Rot14(s string) string {
	result:=""
	for _, ch := range s {
		if ch >= 'A' && ch <= 'L' || ch >='a' && ch <= 'l' {
			result += string(ch+14)
		} else if ch >= 'l' && ch <= 'z' || ch >='L' && ch <= 'Z' {
			result += string(ch-12)
		} else {
			return result + string(ch + '0')
		}
	}
	return result
}