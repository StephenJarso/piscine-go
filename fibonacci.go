package piscine

func Fibonacci(index int) int {
 values := 0
 if index < 0 {
 	return -1
 }
 if index == 0 {
 	return 0
 }
 if index == 1 {
 	return 1
 }
 values = Fibonacci(index-1) + Fibonacci(index-2)
 return values
}
