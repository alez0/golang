# Daily Temperatures

**Module:** 08-stacks-queues · **Difficulty:** Medium · **Target:** 25 min

## Theory

For each day, find the next day with a strictly higher temperature. The brute force is
O(n²). The monotonic stack does it in O(n):

Keep a stack of **indices** with temperatures in **decreasing** order. For each new index
`i`:

```
for stack not empty and temps[stack.top] < temps[i]:
    j = stack.pop()
    answer[j] = i - j
stack.push(i)
```

Why O(n): each index is pushed once and popped at most once, so the inner `for` runs at
most `n` times in total, not per iteration. That amortised argument is the actual
interview content — say it.

At the end, indices left on the stack have no warmer day → `0` (default value, so no work).

Storing indices rather than values is essential: the answer is a distance in days, and the
index gives you both the position and the value via `temps[idx]`.

## Task

Implement:

```go
func DailyTemperatures(t []int) []int
```

- Return a slice where `out[i]` is the number of days you must wait after day `i` for a
  strictly warmer temperature.
- `0` if no warmer day exists.
- Empty input returns an empty slice.

## Examples

```
DailyTemperatures([73,74,75,71,69,72,76,73]) -> [1,1,4,2,1,1,0,0]
DailyTemperatures([30,40,50,60])             -> [1,1,1,0]
DailyTemperatures([90,80,70])                -> [0,0,0]
DailyTemperatures([55])                      -> [0]
DailyTemperatures([])                        -> []
```

## Constraints

- `0 <= len(t) <= 10^5`
- `30 <= t[i] <= 100`

## Complexity target

- Time **O(n)**, space **O(n)**.

## Test cases (see `daily-temperatures_test.go`)

| t | expected |
|---|----------|
| `[73,74,75,71,69,72,76,73]` | `[1,1,4,2,1,1,0,0]` |
| `[30,40,50,60]` | `[1,1,1,0]` |
| `[30,60,90]` | `[1,1,0]` |
| `[90,80,70]` | `[0,0,0]` |
| `[55]` | `[0]` |
| `[]` | `[]` |
| `[70,70,70]` | `[0,0,0]` (strictly warmer only) |
| `[70,71,70,72]` | `[1,2,1,0]` |

## Hints

1. `ans := make([]int, len(t))` — zeros are already correct for days with no warmer day.
2. `stack := make([]int, 0, len(t))` holds indices.
3. Compare `t[stack[len(stack)-1]] < t[i]` — strictly less, so equal temperatures do not
   count.
4. Pop in a loop, not once.

## Follow-ups

- Next **greater** element in a circular array.
- Largest rectangle in a histogram — same monotonic stack, different bookkeeping.
- Stock span problem: count consecutive days with a lower-or-equal price.
- Trapping rain water with a monotonic stack vs two pointers.
- What changes if "warmer" means `>=` instead of `>`?
