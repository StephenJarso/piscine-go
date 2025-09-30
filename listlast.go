package piscine

func ListLast(l *List) interface{} {
	n := l.Tail
	for n.Tail != nil {
		n = n.Tail
	}
	return n.Data
}
