package shapes

import "fmt"

func RunDemo() {
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println("=== Shapes ===")
	for _, s := range list {
		fmt.Printf("%-10s area: %-8.2f perimeter: %.2f\n", shapeName(s), s.Area(), s.Perimeter())
	}
}

func shapeName(s Shape) string {
	switch s.(type) {
	case Rectangle:
		return "Rectangle"
	case Circle:
		return "Circle"
	case Square:
		return "Square"
	case Triangle:
		return "Triangle"
	default:
		return "Unknown"
	}
}
