# Mock Set 03 — DP, Heaps, I/O

**Budget:** 90 minutes · **Pass bar:** 6/9 (the last problem is heavier) · **Allowed:** Go docs.

This is the closest to a real take-home: one DP, one heap, one JSON/IO task with validation.

## Problem 1 — Coin change (25 min)

Implement `CoinChange(coins []int, amount int) int`.

Requirements:

- Bottom-up DP, O(amount · len(coins)) time.
- Use `amount+1` as the unreachable sentinel and explain why it is safe.
- Handle `amount == 0`, impossible amounts, and duplicate coin values.
- Give the greedy counterexample for `[1,3,4], 6`.

Reference: [`../14-dynamic-programming/coin-change.md`](../14-dynamic-programming/coin-change.md)

## Problem 2 — Top K frequent (25 min)

Implement `TopKFrequent(nums []int, k int) []int` with ordering: count descending, ties by
value ascending.

Requirements:

- Heap-based solution in O(n log k) **and** say why the tie-break is necessary for
  determinism (map iteration order).
- Do not mutate the input.
- Handle `k == 1`, all-distinct input, and ties.

Reference: [`../11-heaps-priority/top-k-frequent.md`](../11-heaps-priority/top-k-frequent.md)

## Problem 3 — JSON inventory (30 min)

Implement `ParseInventory([]byte) ([]Item, error)` and `EncodeInventory([]Item) ([]byte, error)`
per the spec.

Requirements:

- Preserve document order on parse; sort by SKU on encode; never mutate the input.
- Validate empty SKU and negative quantity, with an error that names the item.
- Empty input array decodes to length 0; a nil slice encodes as `[]`, not `null`.
- Compact JSON, no trailing newline.

Reference: [`../17-io-json-cli/json-inventory.md`](../17-io-json-cli/json-inventory.md)

## Problem 4 — CLI wiring (10 min, spoken or coded)

Wrap the inventory in a `main.go`:

- `flag.String("in", "-", "input path")`
- read stdin when the path is `-`
- print the encoded result to stdout
- exit code 1 with the error on stderr for invalid input

Which parts would you change to stream a 5 MB file instead of reading it all?

## Self-check before the timer ends

- [ ] Every error path returns a wrapped error with context.
- [ ] No `log.Fatal` inside library code.
- [ ] JSON output is byte-for-byte deterministic.
- [ ] `go vet ./...` is clean.

## Debrief

| Problem | Score | Minutes | Failure mode |
|---------|-------|---------|--------------|
| coin-change | | | |
| top-k-frequent | | | |
| json-inventory | | | |
| CLI wiring | | | |
