# JSON Inventory

**Module:** 17-io-json-cli · **Difficulty:** Medium · **Target:** 30 min

## Theory

Decode → validate → re-encode is the shape of most API and take-home work, and it is where
interviews find out whether you handle errors deliberately.

**Decoding.**
```go
var items []Item
if err := json.Unmarshal(data, &items); err != nil {
    return nil, fmt.Errorf("parse inventory: %w", err)
}
```
`json.Unmarshal` handles unknown fields silently, requires the target to be a pointer, and
needs **exported** fields. Struct tags define the wire names:
`json:"sku"`, combined with `omitempty` when a field may be absent.

**Validation.** JSON validity is not business validity. After decoding, check:

- `SKU` is non-empty (trimmed),
- `Qty >= 0`.

Return an error that says **which** item failed — include the index or SKU. Errors with
context are the difference between a 10-second fix and a 10-minute one.

**Encoding.** `json.Marshal` produces compact JSON with fields in struct declaration order.
For deterministic output, sort a **copy** before marshalling; otherwise the byte-for-byte
comparison in tests (and in golden-file tests) is unstable. `json.MarshalIndent` when humans
read it, plain `Marshal` on the wire.

Go-specific traps:

- `json.Marshal` escapes `<`, `>`, `&` as `\u003c` etc. by default. Use an `Encoder` with
  `SetEscapeHTML(false)` if that matters.
- Marshalling `nil` gives `null`, not `[]`. Initialise `items := []Item{}` when the API
  promises an array.
- Numbers decode into `float64` in a `map[string]any`; decode into a typed struct instead.

## Task

Implement:

```go
type Item struct {
    SKU  string `json:"sku"`
    Name string `json:"name"`
    Qty  int    `json:"qty"`
}

func ParseInventory(data []byte) ([]Item, error)
func EncodeInventory(items []Item) ([]byte, error)
```

`ParseInventory`:
- Decode a JSON array of items, preserving document order.
- Return an error wrapping the JSON error for malformed input.
- Return an error when any `SKU` is empty after `TrimSpace`, or any `Qty < 0`. Mention the
  offending index or SKU in the message.
- `[]` decodes to a length-0 slice, not an error.

`EncodeInventory`:
- Sort a copy by `SKU` ascending (do not mutate the caller's slice).
- Return compact JSON (`json.Marshal`), no trailing newline.

## Examples

```
ParseInventory([]byte(`[{"sku":"b2","name":"Nut","qty":5},{"sku":"a1","name":"Bolt","qty":10}]`))
  -> [{b2 Nut 5} {a1 Bolt 10}]     // document order preserved

ParseInventory([]byte(`[]`))        -> [], nil
ParseInventory([]byte(`not json`))  -> nil, wrapped error
ParseInventory([]byte(`[{"sku":"","name":"X","qty":1}]`)) -> nil, error

EncodeInventory([{b2 Nut 5} {a1 Bolt 10}])
  -> [{"sku":"a1","name":"Bolt","qty":10},{"sku":"b2","name":"Nut","qty":5}]
```

## Constraints

- Input up to 5 MB.
- SKUs are ASCII; names may contain Unicode.
- Quantities fit in `int`.

## Complexity target

- Time **O(n log n)** for the sort in encode, **O(n)** for parse; space **O(n)**.

## Test cases (see `json-inventory_test.go`)

| case | assertion |
|------|-----------|
| two items | order preserved as in the document |
| empty array | length 0, no error |
| malformed JSON | non-nil error |
| empty SKU | non-nil error mentioning the index or SKU |
| whitespace SKU | non-nil error |
| negative qty | non-nil error |
| duplicate SKUs | allowed on parse, sorted adjacent on encode |
| encode unsorted | exact JSON string, sorted by SKU |
| encode empty | `[]` |
| encode does not mutate | input order unchanged |

## Hints

1. `var items []Item; err := json.Unmarshal(data, &items)`.
2. `fmt.Errorf("parse inventory: %w", err)` for the decode error.
3. Validation loop: `for i, it := range items { if strings.TrimSpace(it.SKU) == "" { return nil, fmt.Errorf("item %d: empty sku", i) } ... }`.
4. Encode: `sorted := append([]Item(nil), items...); sort.Slice(sorted, func(i, j int) bool { return sorted[i].SKU < sorted[j].SKU })`.
5. If `items` is nil, return `[]byte("[]")` (marshal a `[]Item{}` instead) — the tests expect
   an array, not `null`.

## Follow-ups

- Stream a large array with `json.Decoder` (`Token`/`More`) instead of `Unmarshal`.
- Add `omitempty` to `Name` and see how encode output changes.
- Validate SKU format (`^[a-z]{2}\d{2}$`) with `regexp` — or without it.
- Support both an array and `{"items": [...]}` envelopes with a custom `UnmarshalJSON`.
- Add a `main.go` with `flag.String("file", "-", ...)` reading stdin when the path is `-`.
- Why does `json.Marshal` of a nil slice produce `null` and why is that a common API bug?
