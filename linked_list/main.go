package main

import (
	"fmt"
)

type Node struct {
	data int
	Next *Node
}

type Linked_list struct {
	Head *Node
}

func (l *Linked_list) Insert(data int) {
	newNode := &Node{data: data}
	if l.Head == nil {
		l.Head = newNode
		return
	}

	current := l.Head
	for current.Next != nil {
		current = current.Next
	}
	current.Next = newNode
}

func (l *Linked_list) Display() {
	current := l.Head
	for current != nil {
		fmt.Print(current.data, " -> ")
		current = current.Next
	}
	fmt.Println("nil")
}

func main() {
	list := &Linked_list{}
	list.Insert(1)
	list.Insert(2)
	list.Insert(3)
	list.Display()
}

