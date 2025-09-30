package piscine

import (
	"fmt"
)

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := NodeL{Data: data}
	if l.Head == nil {
		l.Head = &NewNode
		l.Tail = &Newnode
	} else {
		l.Tail = &newNode
	}
}

func printList(l *List) {
	if l.Head == nil {
		return
	}
	currentNode = l.Head
	for currentNode != nil {
		fmt.Println(currentNode.data)
		currentNode = currentNode.Next
	}
}
