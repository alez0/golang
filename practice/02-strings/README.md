# 02 · Strings

**Focus:** byte vs rune, splitting, reversing, frequency counting.
**Go APIs:** `strings.Fields`, `strings.Join`, `strings.Builder`, `[]rune`, `unicode`.
**Target time:** 15–20 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [reverse-words](reverse-words.md) | Easy | 15 min |
| 2 | [anagram-check](anagram-check.md) | Easy | 15 min |

## Theory you must be able to recite

- A Go `string` is an immutable **byte** slice, conventionally UTF-8. `len(s)` is bytes.
  `s[i]` is a `byte`. `for i, r := range s` decodes runes; `[]rune(s)` materialises them.
- `strings.Fields` splits on any run of Unicode whitespace and drops empty fields — the
  right tool for "reverse the words with normalised spacing". `strings.Split(s, " ")` is not.
- Building output: `strings.Builder` with `Grow` is O(n). `+` in a loop is O(n²).
- Reversing a string by swapping `s[i]`/`s[j]` breaks multi-byte characters. Convert to
  `[]rune` first when the input may be non-ASCII.
- Frequency counting: for lowercase ASCII, `var count [26]int` beats a map — no hashing,
  no allocation, and it signals O(1) space.

## Common pitfalls

- Iterating bytes and assuming one byte per character.
- `strings.TrimSpace` fixes surrounding space but not inner double spaces — use `Fields`.
- Comparing `rune` (int32) to a `byte` literal: `r == 'a'` is fine, `s[0] == 'a'` is a
  byte comparison; mixing them silently compiles but means different things.

## Review checklist

- [ ] Can explain when `[]rune` is necessary.
- [ ] Used `strings.Fields` for whitespace normalisation.
- [ ] Knows the O(1)-space `[26]int` anagram trick.
- [ ] Re-solved one problem from a blank file.
