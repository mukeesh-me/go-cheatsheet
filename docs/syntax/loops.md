---
title: Loops
---

# Loops

Go has one loop keyword: `for`. It covers counted loops, while loops, infinite loops, and `range` loops.

## Three-clause for loop (`for init; cond; post`) {#for-clause}

Runs the init statement once, then repeats the block and the post statement while the condition is true.

| Form | Meaning |
|---|---|
| `for i := 0; i < n; i++ { ... }` | Counted loop |
| `for i, j := 0, n-1; i < j; i, j = i+1, j-1 { ... }` | Two variables. The post statement is one assignment. |
| `for ; cond; { ... }` | Init and post left out. `gofmt` writes it as `for cond`. |
| `for i := 0; ; i++ { ... }` | No condition: the loop runs until `break` or `return` |

```go body imports=fmt
for i := 0; i < 3; i++ {
	fmt.Println("i =", i)
}
s := []int{1, 2, 3, 4}
for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
	s[i], s[j] = s[j], s[i]
}
fmt.Println(s)
// Output:
// i = 0
// i = 1
// i = 2
// [4 3 2 1]
```

**Watch out:** The init statement can be a short variable declaration. The post statement cannot: `i := i + 1` is not allowed there.
There are no parentheses around the three clauses. The braces are always necessary.

<DocLink href="https://go.dev/ref/spec#For_clause" />

## Condition-only for loop (while loop) {#for-condition}

Repeats the block while one boolean condition is true. Go has no `while` keyword.

| Form | Meaning |
|---|---|
| `for cond { ... }` | Tests `cond` before each iteration |
| `for x > 0 { x /= 2 }` | The body must change the condition, or the loop does not end |

```go body imports=fmt
n := 100
steps := 0
for n > 1 {
	n /= 2
	steps++
}
fmt.Println(n, steps)
// Output:
// 1 6
```

<DocLink href="https://go.dev/ref/spec#For_condition" />

## Infinite loop (`for { }`) {#infinite-loop}

A `for` with no condition repeats until a `break`, `return`, `goto`, or panic ends it.

| Form | Meaning |
|---|---|
| `for { ... }` | The same as `for true { ... }` |
| `for { select { ... } }` | Common form for a goroutine that serves a channel |

```go body imports=fmt
count := 0
for {
	count++
	if count == 3 {
		break
	}
}
fmt.Println(count)
// Output:
// 3
```

**Watch out:** A function that ends with `for { }` and no `break` does not need a `return` statement. The loop is a terminating statement.

<DocLink href="https://go.dev/ref/spec#For_statements" />

## Range clause (`for range`) {#range}

A `for` statement with a `range` clause gives one or two iteration values for each element of the range expression.

| Form | Meaning |
|---|---|
| `for k, v := range x { ... }` | Declares new iteration variables |
| `for k := range x { ... }` | First value only |
| `for _, v := range x { ... }` | Second value only |
| `for k, v = range x { ... }` | Assigns to existing variables |
| Range over `[n]E`, `*[n]E`, `[]E` | Index `int`, element `E` |
| Range over `string` | Byte index `int`, `rune` |
| Range over `map[K]V` | Key `K`, value `V` |
| Range over `chan E` | Element `E` only |
| Range over an integer `n` | Values 0 to `n-1` only |
| Range over `func(yield func(K, V) bool)` | Values that the function passes to `yield` |

```go body imports=fmt
var i int
var v string
for i, v = range []string{"a", "b", "c"} {
}
fmt.Println(i, v) // the last values stay after the loop
// Output:
// 2 c
```

**Watch out:** The range expression is evaluated one time, before the first iteration.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over a slice or array (`for i, v := range s`) {#range-slice}

Gives each index and a copy of each element, from index 0 up.

| Form | Meaning |
|---|---|
| `for i, v := range s` | Index `i` and a copy `v` of `s[i]` |
| `for i := range s` | Index only. The elements are not read. |
| `for i := range &arr` | Pointer to an array: the array is not copied |
| `for i, v := range arr` | An array value is copied before the loop starts |
| Nil slice | Zero iterations |

```go body imports=fmt
s := []string{"a", "b"}
for i, v := range s {
	fmt.Println(i, v)
}
arr := [3]int{1, 2, 3}
for i := range &arr {
	arr[i] *= 10
}
fmt.Println(arr)
// Output:
// 0 a
// 1 b
// [10 20 30]
```

**Watch out:** `v` is a copy. Writing to `v` does not change the slice. Write to `s[i]` instead.
The number of iterations is fixed at the start. An `append` in the loop does not add iterations.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over a string (`for i, r := range str`) {#range-string}

Decodes the string as UTF-8 and gives the byte index and the `rune` of each code point.

| Form | Meaning |
|---|---|
| `for i, r := range str` | Byte index of the first byte of each code point, and the code point |
| `for i := range str` | Start byte index of each code point |
| `for i := 0; i < len(str); i++` | Byte by byte. `str[i]` is a `byte`. |
| Invalid UTF-8 | The rune is `0xFFFD`, and the index moves one byte |

```go body imports=fmt
for i, r := range "héllo" {
	fmt.Println(i, string(r))
}
// Output:
// 0 h
// 1 é
// 3 l
// 4 l
// 5 o
```

**Watch out:** The index skips values for runes that use more than one byte. Use `utf8.RuneCountInString` to count runes.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over a map (`for k, v := range m`) {#range-map}

Gives each key and value of a map, in no specified order.

| Form | Meaning |
|---|---|
| `for k, v := range m` | Key and a copy of the value |
| `for k := range m` | Keys only |
| `delete(m, k)` in the loop | Allowed. A deleted entry that was not reached yet is not produced. |
| New entry in the loop | It can be produced or skipped |
| Nil map | Zero iterations |

```go body imports=fmt
ages := map[string]int{"ann": 31, "bob": 25}
for name, age := range ages {
	fmt.Println(name, age)
}
// Unordered output:
// ann 31
// bob 25
```

```go body imports=fmt,maps,slices
m := map[string]int{"b": 2, "c": 3, "a": 1}
for _, k := range slices.Sorted(maps.Keys(m)) { // sorted keys
	fmt.Println(k, m[k])
}
// Output:
// a 1
// b 2
// c 3
```

**Watch out:** Do not depend on the order. Implementation detail: the `gc` runtime changes the order on purpose from one loop to the next.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over a channel (`for v := range ch`) {#range-channel}

Receives values from a channel until the channel is closed and empty.

| Form | Meaning |
|---|---|
| `for v := range ch` | One iteration variable only: the received value |
| `for range ch` | Receives and discards each value |
| Nil channel | Blocks forever |

```go body imports=fmt
ch := make(chan int, 3)
ch <- 1
ch <- 2
close(ch)
for v := range ch {
	fmt.Println(v)
}
// Output:
// 1
// 2
```

**Watch out:** The loop ends only when the channel is closed. More forms are on [Goroutines and channels](./goroutines-and-channels#range-over-channel).

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over an integer (`for i := range n`) {#range-integer}

Repeats the block `n` times, with the values 0 to `n-1`.

| Form | Meaning |
|---|---|
| `for i := range n` | `i` is 0, 1, ..., `n-1`. `i` has the type of `n`. |
| `for i := range 10` | Untyped constant: `i` has the default type `int` |
| `for range n` | Repeats `n` times with no variable |
| `n <= 0` | Zero iterations |

```go body imports=fmt
for i := range 3 {
	fmt.Println("i =", i)
}
var n uint8 = 2
for i := range n {
	fmt.Printf("%T %d\n", i, i)
}
// Output:
// i = 0
// i = 1
// i = 2
// uint8 0
// uint8 1
```

<SinceBadge v="1.22" />

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range over function (iterator) {#range-over-function}

Ranges over an iterator function. The loop body runs once for each call of `yield`.

| Form | Meaning |
|---|---|
| `for range f` | `f` has type `func(yield func() bool)` |
| `for v := range seq` | `seq` has type `func(yield func(V) bool)`, which is `iter.Seq[V]` |
| `for k, v := range seq2` | `seq2` has type `func(yield func(K, V) bool)`, which is `iter.Seq2[K, V]` |
| `break` or `return` in the body | `yield` returns false. The iterator must stop. |

```go body imports=fmt
countdown := func(yield func(int) bool) {
	for i := 3; i > 0; i-- {
		if !yield(i) {
			return // the loop body stopped the loop
		}
	}
}
for n := range countdown {
	fmt.Println(n)
}
// Output:
// 3
// 2
// 1
```

```go body imports=fmt,slices
for i, v := range slices.Backward([]string{"x", "y", "z"}) {
	if i == 0 {
		break
	}
	fmt.Println(i, v)
}
// Output:
// 2 z
// 1 y
```

**Watch out:** An iterator must not call `yield` again after `yield` returns false. Implementation detail: the `gc` runtime panics.

<SinceBadge v="1.23" />

<DocLink href="https://go.dev/ref/spec#For_range" />

## Range with no variables (`for range x`) {#range-no-variables}

Repeats the block once for each element and does not declare an iteration variable.

| Form | Meaning |
|---|---|
| `for range x` | One iteration for each element of `x` |
| `for i := range x` | First value only |
| `for _, v := range x` | Second value only |
| `for i, _ := range x` | The same as `for i := range x` |

```go body imports=fmt
s := []string{"a", "b", "c"}
count := 0
for range s {
	count++
}
fmt.Println(count)
// Output:
// 3
```

<DocLink href="https://go.dev/ref/spec#For_range" />

## Per-iteration loop variables {#loop-variables}

Each iteration of a `for` loop has its own new copy of each variable that the loop declares with `:=`.

| Form | Meaning |
|---|---|
| `for i := 0; i < n; i++` | A new `i` in each iteration. The post statement changes the next copy. |
| `for i, v := range x` | New `i` and `v` in each iteration |
| `go 1.21` or earlier in `go.mod` | Old rule: one variable shared by all iterations |
| `i := i` in the body | A copy that is not necessary with the new rule |

```go body imports=fmt
var prints []func()
for i := 0; i < 3; i++ {
	prints = append(prints, func() { fmt.Println(i) })
}
for _, p := range prints {
	p() // each closure has its own i
}
// Output:
// 0
// 1
// 2
```

**Watch out:** The rule depends on the `go` line in the `go.mod` file of the module, not on the toolchain version.
With `go 1.21` or earlier, the snippet prints `3` three times.

<SinceBadge v="1.22" mod />

<DocLink href="https://go.dev/ref/spec#For_clause" />

## Break statement (`break`) {#break}

Ends the innermost `for`, `switch`, or `select` statement at once.

| Form | Meaning |
|---|---|
| `break` | Ends the innermost `for`, `switch`, or `select` |
| `break Label` | Ends the labeled `for`, `switch`, or `select` |

```go body imports=fmt
for i := 0; ; i++ {
	if i == 3 {
		break
	}
	fmt.Println(i)
}
// Output:
// 0
// 1
// 2
```

**Watch out:** Inside a `switch` or `select` in a loop, `break` ends only the `switch` or `select`. Use `break Label` to end the loop.

<DocLink href="https://go.dev/ref/spec#Break_statements" />

## Continue statement (`continue`) {#continue}

Stops the current iteration and starts the next iteration of the innermost `for` loop.

| Form | Meaning |
|---|---|
| `continue` | Goes to the next iteration. The post statement runs first. |
| `continue Label` | Goes to the next iteration of the labeled `for` loop |

```go body imports=fmt
for i := range 6 {
	if i%2 == 0 {
		continue
	}
	fmt.Println(i)
}
// Output:
// 1
// 3
// 5
```

**Watch out:** `continue` works only in a `for` loop. In a `switch` that is not in a loop, it does not compile.

<DocLink href="https://go.dev/ref/spec#Continue_statements" />

## Labels (`Label:`) {#labels}

A label names a statement, so that `break`, `continue`, or `goto` can refer to it.

| Form | Meaning |
|---|---|
| `Outer: for ... { ... }` | Labels the `for` statement |
| `break Outer` | Ends the labeled `for`, `switch`, or `select` |
| `continue Outer` | Starts the next iteration of the labeled `for` loop |
| `goto Outer` | Jumps to the labeled statement |

```go
package main

import "fmt"

func main() {
Outer:
	for i := range 3 {
		for j := range 3 {
			if i*j == 2 {
				fmt.Println("stop at", i, j) // stop at 1 2
				break Outer
			}
		}
	}
}
```

```go norun
// norun: does not compile
Unused: // a label that no statement uses
	for range 3 {
	}
// error: label Unused defined and not used
```

**Watch out:** A label belongs to the function body. It does not conflict with variables or types of the same name.

<DocLink href="https://go.dev/ref/spec#Labeled_statements" />

## Goto statement (`goto`) {#goto}

Jumps to a labeled statement in the same function.

| Form | Meaning |
|---|---|
| `goto Label` | Continues at the statement with `Label` |
| Jump over a variable declaration | Not allowed when the variable is in scope at the label |
| Jump into a block from outside | Not allowed |

```go
package main

import "fmt"

func main() {
	i := 0
Loop:
	i++
	if i < 3 {
		goto Loop
	}
	fmt.Println(i)
	// Output:
	// 3
}
```

```go norun
// norun: does not compile
goto Done
n := 1 // goto jumps over this declaration
Done:
	println(n)
// error: goto Done jumps over declaration of n
```

**Watch out:** Use `goto` rarely. A `for` loop or a function is clearer in most code.

<DocLink href="https://go.dev/ref/spec#Goto_statements" />
