package main

import (
	"fmt"
)

type shape interface {
	area() float64
	perimeter() float64
}

type rectangle struct {
	length  float64
	breadth float64
}

func (r rectangle) area() float64 {
	return r.length * r.breadth
}

func (r rectangle) perimeter() float64 {
	return 2 * (r.length + r.breadth)
}

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return 3.14 * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * 3.14 * c.radius
}
func main() {
	r := rectangle{length: 5, breadth: 3}
	c := circle{radius: 4}

	fmt.Println("area of rectangle:", r.area())
	fmt.Println("perimeter of rectangle:", r.perimeter())
	fmt.Println("area of circle:", c.area())
	fmt.Println("perimeter of circle:", c.perimeter())
	fmt.Println("implementing interface")
}

// type person interface {
// 	getname() string
// 	getheight() float64
// }

// type student struct {
// 	name   string
// 	height float64
// }

// func (s student) getname() string {
// 	return s.name
// }

// func (s student) getheight() float64 {
// 	return s.height
// }

// func display(p person) {
// 	fmt.Println("Name:", p.getname())
// 	fmt.Println("Height:", p.getheight())
// }
// func main() {
// 	s := []student{
// 		{"Alice", 5.5},
// 		{"Bob", 6.0},
// 		{"Charlie", 5.8},
// 	}
// 	for _, student := range s {
// 		display(student)
// 	}
// }

// type Motor interface {
// 	mileage() int
// }

// type news interface {
// 	brand() string
// }

// type car struct {
// 	brandName string
// 	kmph      int
// }

// func (c car) mileage() int {
// 	return c.kmph * 12
// }
// func (c car) brand() string {
// 	return c.brandName
// }

// func info(m Motor) {
// 	fmt.Println("Mileage:", m.mileage())
// }
// func info2(n news) {
// 	fmt.Println("Brand:", n.brand())
// }

// func main() {
// 	c := []car{
// 		{brandName: "toyota", kmph: 20},
// 		{brandName: "honda", kmph: 25},
// 		{brandName: "ford", kmph: 15},
// 		{brandName: "bmw", kmph: 30},
// 	}
// 	for _, v := range c {
// 		info(v)
// 		info2(v)
// 	}

// }
