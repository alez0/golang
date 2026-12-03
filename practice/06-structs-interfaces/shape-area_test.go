package structs

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestRectangle(t *testing.T) {
	tests := []struct {
		name          string
		rect          *Rectangle
		wantArea      float64
		wantPerimeter float64
	}{
		{"2x3", &Rectangle{W: 2, H: 3}, 6, 10},
		{"unit square", &Rectangle{W: 1, H: 1}, 1, 4},
		{"wide", &Rectangle{W: 10, H: 0.5}, 5, 21},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rect.Area(); !almostEqual(got, tt.wantArea) {
				t.Errorf("Area() = %v, want %v", got, tt.wantArea)
			}
			if got := tt.rect.Perimeter(); !almostEqual(got, tt.wantPerimeter) {
				t.Errorf("Perimeter() = %v, want %v", got, tt.wantPerimeter)
			}
		})
	}
}

func TestCircle(t *testing.T) {
	tests := []struct {
		name          string
		circle        *Circle
		wantArea      float64
		wantPerimeter float64
	}{
		{"r=1", &Circle{R: 1}, math.Pi, 2 * math.Pi},
		{"r=2", &Circle{R: 2}, 4 * math.Pi, 4 * math.Pi},
		{"r=0.5", &Circle{R: 0.5}, 0.25 * math.Pi, math.Pi},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.circle.Area(); !almostEqual(got, tt.wantArea) {
				t.Errorf("Area() = %v, want %v", got, tt.wantArea)
			}
			if got := tt.circle.Perimeter(); !almostEqual(got, tt.wantPerimeter) {
				t.Errorf("Perimeter() = %v, want %v", got, tt.wantPerimeter)
			}
		})
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		&Rectangle{W: 2, H: 3},
		&Circle{R: 2},
	}
	if got, want := TotalArea(shapes), 6+4*math.Pi; !almostEqual(got, want) {
		t.Errorf("TotalArea = %v, want %v", got, want)
	}
	if got := TotalArea(nil); got != 0 {
		t.Errorf("TotalArea(nil) = %v, want 0", got)
	}
	if got := TotalArea([]Shape{}); got != 0 {
		t.Errorf("TotalArea(empty) = %v, want 0", got)
	}
}

// The interface must be satisfiable by pointers, which is what the tests rely on.
func TestShapeInterface(t *testing.T) {
	var shapes = []Shape{&Rectangle{W: 1, H: 1}, &Circle{R: 1}}
	for i, s := range shapes {
		if s.Area() <= 0 || s.Perimeter() <= 0 {
			t.Errorf("shape %d has non-positive area or perimeter: area=%v perimeter=%v", i, s.Area(), s.Perimeter())
		}
	}
}
