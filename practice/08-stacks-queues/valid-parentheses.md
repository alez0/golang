# Valid Parentheses

**Module:** 08-stacks-queues · **Difficulty:** Easy · **Target:** 15 min

## Theory

Brackets nest, so the *most recent* unmatched opener is always the one that must match the
next closer. That is LIFO, and it is the textbook reason stacks exist.

```
for each ch:
    if opener: push expected closer
    else if stack empty or pop() != ch: return false
return stack is empty
```

The trick of pushing the **expected closer** instead of the opener saves a lookup table at
pop time. Either style is fine; be able to explain both.

The final empty check is the part people forget: `"((("` never fails inside the loop, it
fails only at the end.

Complexity: O(n) time, O(n) space in the worst case (`"((((("`).

## Task

Implement:

```go
func ValidParentheses(s string) bool
```

- `s` contains only the characters `()[]{}`.
- A string is valid if every opener is closed by the matching type, in the correct order.
- The empty string is valid.

## Examples

```
ValidParentheses("()")       -> true
ValidParentheses("()[]{}")   -> true
ValidParentheses("(]")       -> false
ValidParentheses("([)]")     -> false
ValidParentheses("{[]}")     -> true
ValidParentheses("")         -> true
ValidParentheses("(")        -> false
ValidParentheses(")(")       -> false
ValidParentheses("(){}}{")   -> false
```

## Constraints

- `0 <= len(s) <= 10^4`
- Only bracket characters.

## Complexity target

- Time **O(n)**, space **O(n)**.

## Test cases (see `valid-parentheses_test.go`)

| s | expected | why |
|---|----------|-----|
| `"()"` | true | simple pair |
| `"()[]{}"` | true | three pairs |
| `"(]"` | false | wrong type |
| `"([)]"` | false | interleaved |
| `"{[]}"` | true | nested |
| `""` | true | empty |
| `"("` | false | unmatched opener |
| `")("` | false | closer first |
| `"((("` | false | only openers |
| `"(){}}{"` | false | extra closer |
| `"(((((((((())))))))))"` | true | deep nesting |

## Hints

1. `stack := make([]byte, 0, len(s))`.
2. Push the **expected** closer: `case '(': stack = append(stack, ')')`.
3. On a closer: `if len(stack) == 0 || stack[len(stack)-1] != ch { return false }` then
   `stack = stack[:len(stack)-1]`.
4. `return len(stack) == 0`.

## Follow-ups

- Support only one bracket type, O(1) space (counter).
- Minimum number of removals to make it valid (DP or stack with counts).
- Longest valid parentheses substring.
- Why is a `switch` on `byte` safe here while a `[]rune` version would be slower?
