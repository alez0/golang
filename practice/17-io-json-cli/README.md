# 17 · I/O, JSON & CLI

**Focus:** `io.Reader`/`io.Writer`, `bufio`, `encoding/json`, validation, `flag`.
**Go APIs:** `io.Reader`, `bufio.Scanner`, `json.Unmarshal`, `json.Marshal`, `flag`, `os.Stdin`.
**Target time:** 25–30 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [word-count](word-count.md) | Medium | 25 min |
| 2 | [json-inventory](json-inventory.md) | Medium | 30 min |

## Theory you must be able to recite

- `io.Reader` is `Read(p []byte) (n int, err error)`. Anything with that method can be read
  — files, sockets, `bytes.Buffer`, `strings.Reader`. **Design against the interface, not
  the concrete type**; that is why the tests pass a `strings.Reader`.
- `io.EOF` is a normal end-of-stream signal, not a failure. `bufio.Scanner` hides it: the
  loop ends and `sc.Err()` reports only real errors. Always check `sc.Err()`.
- `bufio.Scanner` splits by lines by default, has a 64 KiB token limit (`sc.Buffer` raises
  it), and is slower than `bufio.Reader` only for pathological inputs.
- `json.Unmarshal` needs an exported struct or a pointer target. Struct tags map field names:
  `json:"sku"`. Unknown fields are ignored unless `Decoder.DisallowUnknownFields`.
- `json.Marshal` never returns an error for ordinary structs; it fails for `chan`, `func`,
  NaN/Inf floats, and cyclic structures.
- `json.MarshalIndent` for human output, `json.Marshal` for wire format. `bytes.Buffer` +
  `Encoder` streams instead of allocating the whole document.
- Validate **after** decoding: a syntactically valid document can still be semantically
  wrong (empty SKU, negative quantity).
- Wrap decode errors with context: `fmt.Errorf("parse inventory: %w", err)` — this is exactly
  the module 07 habit applied to I/O.

## HackerRank I/O patterns

```go
// Line-oriented
sc := bufio.NewScanner(os.Stdin)
for sc.Scan() { line := sc.Text() }

// Token-oriented (whitespace, including newlines)
sc.Split(bufio.ScanWords)
for sc.Scan() { tok := sc.Text() }

// n integers on one line
parts := strings.Fields(line)
for _, p := range parts { v, _ := strconv.Atoi(p) }

// Output: build once, write once
var out strings.Builder
fmt.Fprintf(&out, "%d\n", ans)
fmt.Print(out.String())
```

## Review checklist

- [ ] Can write a function that takes an `io.Reader` and reports errors correctly.
- [ ] Knows to check `sc.Err()` after the scan loop.
- [ ] Can define JSON struct tags and validate decoded data.
- [ ] Can read a whole test case from `os.Stdin` without `fmt.Scan` slowness.
- [ ] Re-solved one problem from a blank file.
