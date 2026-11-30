package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Named struct {
	Name string
}

type Rect struct {
	Named
	W, H float64
}

func (r Rect) Area() float64 {
	return r.W * r.H
}

func (r Rect) Perimeter() float64 {
	return 2 * (r.W + r.H)
}

func (r Rect) String() string {
	return fmt.Sprintf("Rect %q %.2f x %.2f", r.Name, r.W, r.H)
}

// Scale needs a pointer receiver: a value receiver gets a copy of the Rect,
// so it would change the copy's W and H and the caller's Rect would stay the same.
func (r *Rect) Scale(f float64) {
	r.W *= f
	r.H *= f
}

type Circle struct {
	Named
	R float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.R
}

func (c Circle) String() string {
	return fmt.Sprintf("Circle %q r=%.2f", c.Name, c.R)
}

func (c *Circle) Scale(f float64) {
	c.R *= f
}

type Triangle struct {
	Named
	A, B, C float64
}

func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) String() string {
	return fmt.Sprintf("Triangle %q %.2f x %.2f x %.2f", t.Name, t.A, t.B, t.C)
}

func (t *Triangle) Scale(f float64) {
	t.A *= f
	t.B *= f
	t.C *= f
}

func Largest(shapes []Shape) Shape {
	if len(shapes) == 0 {
		return nil
	}
	largest := shapes[0]
	for _, s := range shapes[1:] {
		if s.Area() > largest.Area() {
			largest = s
		}
	}
	return largest
}

func kind(sh Shape) string {
	switch s := sh.(type) {
	case Rect:
		return fmt.Sprintf("rectangle %s (%.2f wide)", s.Name, s.W)
	case Circle:
		return fmt.Sprintf("circle %s (radius %.2f)", s.Name, s.R)
	case Triangle:
		return fmt.Sprintf("triangle %s (sides %.2f, %.2f, %.2f)", s.Name, s.A, s.B, s.C)
	default:
		return fmt.Sprintf("unknown shape %T", s)
	}
}

func main() {
	shapes := []Shape{
		Rect{Named{"door"}, 2, 1},
		Circle{Named{"plate"}, 1.5},
		Triangle{Named{"roof"}, 3, 4, 5},
	}

	fmt.Println("Shapes:")
	for _, s := range shapes {
		fmt.Printf("  %v  area=%.2f  perimeter=%.2f\n", s, s.Area(), s.Perimeter())
	}

	fmt.Println()
	fmt.Println("Kinds:")
	for _, s := range shapes {
		fmt.Println("  " + kind(s))
	}

	fmt.Println()
	fmt.Println("Largest:", Largest(shapes))

	fmt.Println()
	r := Rect{Named{"door"}, 2, 1}
	before := r.Area()
	r.Scale(2)
	fmt.Println("Scale(2):", r)
	fmt.Printf("area before=%.2f after=%.2f (x%.0f)\n", before, r.Area(), r.Area()/before)
}
