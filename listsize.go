package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListSize(l *List) int {
	count := 0
	for node := l.Head ; n != nil; n=node.Next{
		count++
	}
	return count
}
