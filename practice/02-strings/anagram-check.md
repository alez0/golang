# Anagram Check

**Module:** 02-strings · **Difficulty:** Easy · **Target:** 15 min

## Theory

Two strings are anagrams if they are the same multiset of characters. Three solutions,
in increasing order of what they teach:

| Approach | Time | Space | Notes |
|----------|------|-------|-------|
| sort both, compare | O(n log n) | O(n) | shortest to write, destroys input order |
| `map[rune]int` delta | O(n) | O(k) | works for any Unicode, allocates |
| `[26]int` delta | O(n) | O(1) | only for a known alphabet, fastest |

The `[26]int` version: increment for every character of `a`, decrement for every
character of `b`, then verify all counters are zero. Equal length is a prerequisite —
checking it up front rejects most non-anagrams in O(1).

Letters only, lowercase: `c - 'a'` maps `'a'..'z'` to `0..25`. This is safe because the
problem statement restricts the alphabet. With arbitrary Unicode you need
`map[rune]int`, since `rune - 'a'` can go out of range.

## Task

Implement:

```go
func IsAnagram(a, b string) bool
```

- Return `true` if `b` is a permutation of `a`'s characters (same letters, same counts).
- Input is restricted to lowercase ASCII letters `[a-z]`.
- Empty strings are anagrams of each other.
- Different lengths are never anagrams.

## Examples

```
IsAnagram("listen", "silent") -> true
IsAnagram("rat", "car")       -> false
IsAnagram("", "")             -> true
IsAnagram("aab", "abb")       -> false
IsAnagram("abc", "ab")        -> false
```

## Constraints

- `0 <= len(a), len(b) <= 5*10^4`
- Only `'a'..'z'`.

## Complexity target

- Time **O(n)**, space **O(1)** with the array approach.

## Test cases (see `anagram-check_test.go`)

| a | b | expected |
|---|---|----------|
| `"listen"` | `"silent"` | true |
| `"rat"` | `"car"` | false |
| `""` | `""` | true |
| `""` | `"a"` | false |
| `"aab"` | `"abb"` | false |
| `"abc"` | `"ab"` | false |
| `"abc"` | `"cba"` | true |
| `"a"` | `"a"` | true |

## Hints

1. `if len(a) != len(b) { return false }` first.
2. `var count [26]int`; loop over `a` adding, over `b` subtracting.
3. Return `count == [26]int{}` — arrays are comparable, so this is one line, no loop.

## Follow-ups

- Generalise to Unicode; what breaks about `c - 'a'`?
- "Group all anagrams in a list" (module 04) uses the same key idea: sort the letters
  into a canonical form and use it as a map key.
- What if the strings can contain digits and spaces?
