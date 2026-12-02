# Top Words from a Reader

**Module:** 17-io-json-cli · **Difficulty:** Medium · **Target:** 25 min

## Theory

The point of this problem is the **`io.Reader` contract**: you must not assume a file, a
string, or a fixed size. Read incrementally, report real errors, and do not confuse EOF with
failure.

Two ways to split words:

1. `bufio.Scanner` with `bufio.ScanWords` — splits on Unicode whitespace, so `"fox."` stays
   `"fox."` and `"well-known"` stays one token. Not good enough for prose.
2. **Rune scan** with `unicode.IsLetter` — the correct approach here. Accumulate letters
   into a `strings.Builder`, and when a non-letter arrives, flush the word. Numbers,
   punctuation, and whitespace all act as separators, which is what the spec says.

Case folding: `strings.ToLower` on each word. Doing it once per word is O(total input), not
O(n²) — but folding the accumulated buffer with `strings.ToLower(b.String())` allocates;
acceptable, and clearer.

Ordering: count descending, then word ascending for determinism. Map iteration order is
random, so you must sort — this is the module 04 lesson in a realistic setting.

Error handling: `bufio.Scanner` reports I/O errors through `sc.Err()` **after** the loop.
If you return before checking it, a truncated read looks like success. A reader that fails
mid-stream is in the tests.

## Task

Implement:

```go
type WordCount struct {
    Word  string
    Count int
}

func TopWords(r io.Reader, n int) ([]WordCount, error)
```

- Lowercase all words.
- A word is a maximal run of Unicode letters (`unicode.IsLetter`); everything else separates.
- Ignore empty input; `n <= 0` returns an empty slice.
- Return the `n` most frequent words: **count descending, then word ascending**.
- Return a non-nil error if reading `r` fails (wrap it).

## Examples

```
TopWords(strings.NewReader("The quick brown fox. The lazy dog! The fox."), 3)
  -> [{the 3} {fox 2} {brown 1}]

TopWords(strings.NewReader(""), 5)          -> []
TopWords(strings.NewReader("Go go GO"), 1)  -> [{go 3}]
TopWords(strings.NewReader("well-known"), 2) -> [{well 1} {known 1}]
```

## Constraints

- Input up to 10 MB.
- `n` may exceed the number of distinct words.
- Must not buffer the whole input as one string just to `strings.Fields` it (streaming
  matters at 10 MB, and it is the point of the exercise).

## Complexity target

- Time **O(total runes + distinct·log distinct)**, space **O(distinct)** plus the scanner.

## Test cases (see `word-count_test.go`)

| input | n | expected |
|-------|---|----------|
| `"The quick brown fox. The lazy dog! The fox."` | 3 | the 3, fox 2, brown 1 |
| `""` | 5 | empty |
| `"   "` | 5 | empty |
| `"Go go GO"` | 1 | go 3 |
| `"well-known"` | 2 | well 1, known 1 |
| `"a b c"` | 0 | empty |
| `"a a b"` | 10 | a 2, b 1 |
| failing reader | 3 | non-nil error |

## Hints

1. `br := bufio.NewReader(r)` and read runes with `br.ReadRune()`; `io.EOF` ends the loop.
2. Keep `var word strings.Builder`; on a letter, `word.WriteRune(r)`; otherwise flush if
   non-empty.
3. Flush after the loop too — the last word has no separator after it.
4. Count into `map[string]int`, then copy keys into a slice and `sort.Slice`.
5. Return `sc.Err()` (or the reader's error) rather than swallowing it.

## Follow-ups

- Stream the top-n with a heap of size `n` instead of sorting all distinct words (module 11).
- Handle apostrophes (`"don't"` as one word) — what breaks in the naive rune rule?
- Return the total word count and the average word length in the same pass.
- Accept compressed input by wrapping the reader in `gzip.NewReader`.
- Write a `main.go` that reads stdin and prints the table; what changes for 10 MB inputs?
