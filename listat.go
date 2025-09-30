package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	if l == nil || pos < 0 {
		return nil
	}

	index := 0
	for n := l; n != nil; n = n.Next {
		if index == pos {
			return n
		}
		index++
	}

	return nil
}
