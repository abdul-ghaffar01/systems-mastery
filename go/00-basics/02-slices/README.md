# Lesson 02: Slices, properly

Most real-world Go bugs around data come from slice aliasing. After this lesson you should be able to explain every line of the diagnostic's Q1, Q2 and Q9.

## 1. A slice is a 3-word header

```go
type slice struct {
    ptr *T  // pointer to the backing array
    len int // elements you can index
    cap int // elements available from ptr to the end of the array
}
```

Passing a slice copies the **header**, not the data. So the callee can change elements (shared array), but `append` in the callee changes only its own copy of `len`, and possibly `ptr`.

## 2. `append` rules

- `len < cap`: writes in place, so it **mutates the shared backing array**.
- `len == cap`: allocates a bigger array, copies, and the result no longer aliases the original.
- Growth is roughly 2x for small slices and tapers toward 1.25x for large ones. Never rely on the exact value.
- Always use the result: `s = append(s, x)`.

## 3. Controlling aliasing

| Tool | Use |
|---|---|
| `s[lo:hi:max]` | Full slice expression. Caps capacity so a later `append` must copy. |
| `slices.Clone(s)` | Independent copy. |
| `copy(dst, src)` | Copies `min(len(dst), len(src))` elements and returns that count. |

## 4. nil vs empty

```go
var a []int     // nil:   a == nil, len 0
b := []int{}    // empty: b != nil, len 0
```

Both work with `len`, `range` and `append`. They differ in `== nil` checks and JSON encoding (`null` vs `[]`).

## 5. Memory gotcha

`small := huge[:10]` keeps the **whole** `huge` array alive. If you hold on to a tiny piece of a big buffer, copy it out with `slices.Clone(huge[:10])`.

## 6. The `slices` package (Go 1.21+)

`slices.Contains`, `Index`, `Sort`, `SortFunc`, `BinarySearch`, `Insert`, `Delete`, `Compact`, `Reverse`, `Clone`, `Equal`. Know them, but implement the basics yourself once (below).

## Exercises

Implement the functions in [`exercises.go`](exercises.go) **without** the `slices` package, then make the tests pass:

```bash
cd go && go test ./00-basics/02-slices/
```

1. `Reverse`: reverse in place, no allocation.
2. `RemoveAt`: remove index `i` while keeping order.
3. `FilterInPlace`: keep matching elements, reusing the input's backing array (zero allocations; the test checks this).
4. `Chunk`: split into chunks of `size`. Appending to one chunk must **not** overwrite the next chunk (hint: section 3).
