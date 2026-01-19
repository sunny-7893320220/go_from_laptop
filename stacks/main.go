package main

import "fmt"

type Stack struct {
	items []int
}

func (s *Stack) Push(i int) {
	s.items = append(s.items, i)
}

/*************  ✨ Windsurf Command ⭐  *************/
// Pop removes and returns the last item in the stack, or nil if the stack is empty
/*******  d21a68bb-c867-4f49-a4c9-b15cbbd44859  *******/
func (s *Stack) Pop() int {
	toRemove := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return toRemove
}

func main() {
	s := Stack{}
	fmt.Println(s.items)
	s.Push(100)
	s.Push(200)
	s.Push(300)
	s.Push(400)
	s.Push(500)
	s.Push(600)
	s.Push(700)
	s.Push(800)
	s.Push(900)
	s.Push(1000)

	fmt.Println(s.items)
	for i := s.items; i != nil; {
		fmt.Println(s.Pop())
		if len(i) == 0 {
			break
		}
	}
}

// func changeVal(x *int) {
// 	*x = 1000
// }

// func main() {
// 	a := 10
// 	changeVal(&a)
// 	fmt.Println(a) // Output: 100 (changed)
// }
