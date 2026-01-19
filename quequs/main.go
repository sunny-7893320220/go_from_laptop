package main

import (
	"fmt"
)

type Queue struct {
	items []int
}

func (q *Queue) Enqueue(i int) {
	q.items = append(q.items, i)
}
func (q *Queue) Dequeue() []int {
	// toRemove := q.items[0]
	q.items = q.items[1:]
	return q.items
}

func main() {
	q := Queue{}
	q.Enqueue(100)
	q.Enqueue(200)
	q.Enqueue(300)
	q.Enqueue(400)
	q.Enqueue(500)
	q.Enqueue(600)
	q.Enqueue(700)
	q.Enqueue(800)
	q.Enqueue(900)
	for i := q.items; i != nil; i = q.Dequeue() {
		fmt.Println(i)
		if len(i) == 0 {
			break
		}
	}
}
