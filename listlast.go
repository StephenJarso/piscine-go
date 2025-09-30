package piscine

func ListLast(l *List) interface{} {
	n := l.Head
	for n.Next != nil {
		n = n.Next
	}
	return n.Data
}
