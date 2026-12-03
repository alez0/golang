package structs

// Shape is implemented by every geometric shape in this module.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle is a width x height rectangle.
type Rectangle struct {
	W, H float64
}

// Circle is a circle with radius R.
type Circle struct {
	R float64
}

// Area returns the rectangle's area.
//
// TODO: implement.
func (r Rectangle) Area() float64 {
	return 0
}

// Perimeter returns the rectangle's perimeter.
//
// TODO: implement.
func (r Rectangle) Perimeter() float64 {
	return 0
}

// Area returns the circle's area.
//
// TODO: implement.
func (c Circle) Area() float64 {
	return 0
}

// Perimeter returns the circle's circumference.
//
// TODO: implement.
func (c Circle) Perimeter() float64 {
	return 0
}

// TotalArea returns the sum of the areas of shapes.
//
// TODO: implement.
func TotalArea(shapes []Shape) float64 {
	return 0
}
