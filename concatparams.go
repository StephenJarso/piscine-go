package piscine

func ConcatParams(args []string) string {
	length := len(args)
	var result string
	for i := 0; i < length; i++ {
		result = result + args[i]
		if i < length-1 {
			result += "\n"
		}
	}
	return result
}
