# 15 · Bit Manipulation & Math

**Focus:** XOR tricks, popcount recurrences, integer identities.
**Go APIs:** `math/bits` (`OnesCount`, `Len`, `TrailingZeros`), shifts, `&^`.
**Target time:** 15–20 min per problem.

| # | Problem | Difficulty | Target |
|---|---------|-----------|--------|
| 1 | [single-number](single-number.md) | Easy | 15 min |
| 2 | [count-bits](count-bits.md) | Easy | 20 min |

## Theory you must be able to recite

- Operators: `&` and, `|` or, `^` xor, `&^` and-not, `<<`/`>>` shifts, `^x` is **unary
  complement** in Go (not `~x`).
- XOR properties: `x ^ x == 0`, `x ^ 0 == x`, commutative and associative. Everything
  cancels in pairs.
- **`n & (n-1)`** clears the lowest set bit → iterate set bits in O(popcount).
- **`n & -n`** isolates the lowest set bit (two's complement).
- **`n >> 1`** halves; **`n << 1`** doubles. Shifting a **negative signed** int right is an
  arithmetic shift (sign-extends), so cast to `uint` when you mean a logical shift.
- Go's `int` is signed 64-bit on every current platform. `1 << 63` overflows `int`; use
  `uint64` for masks that touch the top bit.
- `math/bits.OnesCount64(x)` is a hardware popcount — mention it, then write the manual
  version because that is what the question asks.

## Common patterns

| Task | Trick |
|------|-------|
| is power of two | `n > 0 && n&(n-1) == 0` |
| lowest set bit | `n & -n` |
| clear lowest set bit | `n & (n-1)` |
| swap two ints | `a ^= b; b ^= a; a ^= b` |
| count set bits | `for n != 0 { n &= n-1; c++ }` |
| subset enumeration | `for m := 0; m < 1<<n; m++` |
| parity of a mask | `bits.OnesCount(uint(m)) % 2` |

## Review checklist

- [ ] Can state the three XOR identities and use them to explain `SingleNumber`.
- [ ] Can derive the popcount DP recurrence `dp[i] = dp[i>>1] + i&1`.
- [ ] Knows `^` is unary complement in Go.
- [ ] Re-solved one problem from a blank file.
