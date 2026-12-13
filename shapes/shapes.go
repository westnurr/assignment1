package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}
func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	p := t.Perimeter() / 2
	if p <= t.SideA || p <= t.SideB || p <= t.SideC {
		return 0
	}
	return math.Sqrt(p * (p - t.SideA) * (p - t.SideB) * (p - t.SideC))
}
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}
func RunDemo() {
	shapes := []Shape{
		Rectangle{Width: 5, Height: 2},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, shape := range shapes {
		switch shape.(type) {
		case Rectangle:
			fmt.Printf("Rectangle area: %.2f perimeter: %.2f\n", shape.Area(), shape.Perimeter())
		case Circle:
			fmt.Printf("Circle area: %.2f perimeter: %.2f\n", shape.Area(), shape.Perimeter())
		case Square:
			fmt.Printf("Square area: %.2f perimeter: %.2f\n", shape.Area(), shape.Perimeter())
		case Triangle:
			fmt.Printf("Triangle are: %.2f perimeter: %.2f\n", shape.Area(), shape.Perimeter())
		}
	}
}
