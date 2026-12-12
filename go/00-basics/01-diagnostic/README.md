# Lesson 01: Diagnostic

You already know Go, so instead of starting from "what is a variable" we find your gaps first.

1. Read each `Q` block in [`main.go`](main.go) and **write down the output you predict**.
2. Run it:
   ```bash
   cd go && go run ./00-basics/01-diagnostic
   ```
3. Tell me which ones you got wrong. Those topics get deeper lessons, and the ones you nailed get skimmed.

<details>
<summary>Answers and explanations (open after running)</summary>

| Q | Output | Why |
|---|---|---|
| 1 | `[1 2 99 4] [1 2 99]` | `b` shares `a`'s backing array and has spare capacity, so `append` writes over `a[2]`. |
| 2 | `[1 2 3 4] [1 2 99]` | `a[:2:2]` caps capacity at 2, so `append` must allocate a new array. |
| 3 | `false` | An interface is (type, value). `(*MyErr, nil)` is not the nil interface `(nil, nil)`. |
| 4 | `6` | `return 3` sets `r = 3`, then the deferred func runs and doubles the named result. |
| 5 | `[{1} {2}]` | `it` is a copy. Use `items[i].n *= 10` to modify in place. |
| 6 | `012` | Since Go 1.22 each iteration has its own `i`. Before 1.22 this printed `333`. |
| 7 | `len=6 indexes=0 1 3 4 5` | `é` is 2 bytes in UTF-8. `range` steps by rune, `len` counts bytes. |
| 8 | `1 true 0 false` | Buffered values are drained first, then you get the zero value and `ok == false`. |
| 9 | `[100 0 0] 3 [100 0 0 4]` | The callee shares the array, so `s[0] = 100` is visible. The caller's slice header still has `len` 3, but the `4` is sitting in the backing array. |
| 10 | `true false` | `%w` wraps. `errors.Is` walks the chain, `==` doesn't. |

</details>
