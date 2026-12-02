# Reverse Words

**Module:** 02-strings · **Difficulty:** Easy · **Target:** 15 min

## Theory

The naive plan — `strings.Split(s, " ")` then reverse — is wrong the moment the input has
two spaces in a row or leading/trailing whitespace, because `Split` keeps empty strings.
`strings.Fields` is the standard-library solution: it splits on Unicode whitespace runs
and returns only non-empty tokens.

Once you have `words := strings.Fields(s)`, reverse the slice in place with two indices
and `strings.Join(words, " ")`. That is O(n) time and O(n) extra space for the result,
which is optimal because the output is a new string.

An alternative that never allocates the token slice: walk the string backwards, copy
each word into a `strings.Builder`. It is O(n) too but strictly harder to get right —
good follow-up material, not a first answer.

## Task

Implement:

```go
func ReverseWords(s string) string
```

- Reverse the order of the words.
- Collapse any run of spaces/tabs/newlines to a single space in the output.
- Trim leading and trailing whitespace.
- Empty or all-whitespace input returns `""`.

## Examples

```
ReverseWords("the sky is blue")     -> "blue is sky the"
ReverseWords("  hello   world  ")   -> "world hello"
ReverseWords("a good   example")    -> "example good a"
ReverseWords("single")              -> "single"
ReverseWords("   ")                 -> ""
```

## Constraints

- `0 <= len(s) <= 10^5`
- Input may contain any whitespace; words are separated by at least one whitespace char.

## Complexity target

- Time **O(n)**, space **O(n)**.

## Test cases (see `reverse-words_test.go`)

| input | expected |
|-------|----------|
| `"the sky is blue"` | `"blue is sky the"` |
| `"  hello   world  "` | `"world hello"` |
| `"a good   example"` | `"example good a"` |
| `"single"` | `"single"` |
| `""` | `""` |
| `"   \t\n "` | `""` |
| `"one two three four"` | `"four three two one"` |

## Hints

1. `words := strings.Fields(s)`; if `len(words) == 0` return `""` early.
2. Reverse with `for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 { words[i], words[j] = words[j], words[i] }`.
3. `strings.Join(words, " ")` — join with exactly one space.

## Follow-ups

- Do it in O(1) extra space if `s` were a `[]byte` (reverse the whole slice, then reverse
  each word). Why does Go's immutable `string` make this impossible without an allocation?
- Handle punctuation attached to words ("hello, world!" → "world! hello,").
