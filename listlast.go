package piscine

func ListLast(l *List) interface{} {
	
	for n := l.head; n != nil; n = n.Next {
		data := n.Data
	}
	return data
}
