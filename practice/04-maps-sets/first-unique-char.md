# First Unique Character

**Module:** 04-maps-sets · **Difficulty:** Easy · **Target:** 15 min

## Theory

"First non-repeating character" is a two-pass problem. Pass one counts, pass two scans
for the first count of 1. Doing it in one pass is a trap: a character that looks unique
early may repeat later, so you would have to retract earlier answers.

Counting options, in order of interview preference:

| Structure | Time | Space | Trade-off |
|-----------|------|-------|-----------|
| `[26]int` | O(n) | O(1) | only lowercase ASCII |
| `map[rune]int` | O(n) | O(k) | any alphabet, hashing cost |
| `map[byte]int` | O(n) | O(k) | avoids rune decoding if input is ASCII bytes |

The `[26]int` version is the strongest answer when the statement says lowercase letters:
it makes the O(1) space claim legitimate, and `count[c-'a']` is a single arithmetic op.

Return the **byte index**, not the rune ordinal. For pure ASCII they coincide; call that
out so the interviewer knows you noticed.

## Task

Implement:

```go
func FirstUniqueChar(s string) int
```

- Return the index of the first character that appears exactly once.
- Return `-1` if every character repeats or the string is empty.
- Input is lowercase ASCII `[a-z]`.

## Examples

```
FirstUniqueChar("leetcode")     -> 0   // 'l'
FirstUniqueChar("loveleetcode") -> 2   // 'v'
FirstUniqueChar("aabb")         -> -1
FirstUniqueChar("")             -> -1
FirstUniqueChar("dddccdbba")    -> 8   // 'a'
```

## Constraints

- `0 <= len(s) <= 10^5`
- `s` contains only `'a'..'z'`.

## Complexity target

- Time **O(n)**, space **O(1)** (26 counters).

## Test cases (see `first-unique-char_test.go`)

| s | expected | why |
|---|----------|-----|
| `"leetcode"` | 0 | `l` |
| `"loveleetcode"` | 2 | `v` |
| `"aabb"` | -1 | all repeat |
| `""` | -1 | empty |
| `"z"` | 0 | single |
| `"dddccdbba"` | 8 | last char |
| `"abacabad"` | 3 | `c` at index 3 |

## Hints

1. `var count [26]int`; first loop `count[c-'a']++`.
2. Second loop over `i, c := range s`: `if count[c-'a'] == 1 { return i }`.
3. Careful: with `range` over a string `i` is the byte index — fine for ASCII, wrong for
   multi-byte input.

## Follow-ups

- Unicode version: which loop changes, and what does "index" mean then?
- Return the character itself instead of the index.
- Find the first character that appears **exactly k** times.
- Stream version: one pass, O(1) space, no second pass — is it possible? (Hint: it is not
  in general, but you can do it if you keep a candidate and a "seen twice" mask.)
