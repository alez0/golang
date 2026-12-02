# Shape Area

**Module:** 06-structs-interfaces · **Difficulty:** Easy · **Target:** 15 min

## Theory

This exercise is about **interface satisfaction**, not geometry. The interface declares
the behaviour; each concrete type implements it independently; a third function consumes
only the interface and knows nothing about rectangles or circles.

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

Key facts to say out loud:

- Satisfaction is implicit. The compiler checks it at the assignment.
- Methods on value receivers mean both `Rectangle` and `*Rectangle` satisfy `Shape`.
  Methods on pointer receivers mean only `*Rectangle` does.
- `TotalArea` takes `[]Shape`; each element is boxed with its dynamic type. Calling
  `Area()` is a dynamic dispatch, but still cheap.
- Interfaces make the consumer extensible without touching its code — the open/closed
  idea, in one function.

Geometry (from memory, it is expected):

| Shape | Area | Perimeter |
|-------|------|-----------|
| Rectangle `W x H` | `W*H` | `2*(W+H)` |
| Circle radius `R` | `π*R²` | `2*π*R` |

Use `math.Pi`, not `3.14`.

## Task

Implement the stubs in `shape-area.go`:

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}

type Rectangle struct{ W, H float64 }
type Circle struct{ R float64 }

func TotalArea(shapes []Shape) float64
```

- `Rectangle` and `Circle` implement `Shape`.
- `TotalArea` returns the sum of `Area()` over all shapes; `nil`/empty returns `0`.
- Use value receivers so both `T` and `*T` satisfy `Shape`.

## Examples

```
Rectangle{2,3}.Area()      -> 6
Rectangle{2,3}.Perimeter() -> 10
Circle{2}.Area()           -> 4π  ≈ 12.566
Circle{2}.Perimeter()      -> 4π  ≈ 12.566
TotalArea([rect 2x3, circle r=2]) -> 6 + 4π ≈ 18.566
TotalArea(nil)             -> 0
```

## Constraints

- Dimensions are positive and finite.
- Comparisons in tests use an epsilon of `1e-9`.

## Complexity target

- Time **O(n)** over the shapes, space **O(1)**.

## Test cases (see `shape-area_test.go`)

| case | expected |
|------|----------|
| rectangle 2×3 area / perimeter | 6 / 10 |
| unit square | 1 / 4 |
| circle r=1 area / perimeter | π / 2π |
| circle r=2 area / perimeter | 4π / 4π |
| total of rectangle + circle | 6 + 4π |
| total of empty list | 0 |

## Hints

1. `func (r Rectangle) Area() float64 { return r.W * r.H }` — value receiver, no pointer.
2. `math.Pi * c.R * c.R` for the area.
3. `TotalArea`: `var total float64; for _, s := range shapes { total += s.Area() }`.
4. Add the compile-time assertion `var _ Shape = Rectangle{}` if you want the compiler to
   police the contract.

## Follow-ups

- Add `Triangle{Base, Height}` and a `Square` that embeds `Rectangle`; how much code do you
  need for each?
- Add `fmt.Stringer` (`String() string`) to `Rectangle`.
- Why does a `[]Shape` holding `Rectangle` values copy the structs on insert? What would
  `[]*Rectangle` change?
- Implement area via a `func (s Shape) area()` method — why is that not allowed?
