---
title: Conditionals and switch
---

# Conditionals and switch

An `if` statement runs a block when a condition is true. A `switch` statement picks one case from many.

## If statement (`if`) {#if}

Runs a block only when a boolean condition is true.

| Form | Meaning |
|---|---|
| `if cond { ... }` | Runs the block when `cond` is true |
| `if a && b { ... }` | Any boolean expression can be the condition |
| `if (cond) { ... }` | Parentheses are allowed but not needed. `gofmt` removes them. |

```go body imports=fmt
x := 7
if x > 5 {
	fmt.Println("big")
}
if x%2 == 0 {
	fmt.Println("even")
}
// Output:
// big
```

```go norun
// norun: does not compile
x := 1
if x { // the condition must be a boolean
	x++
}
// error: non-boolean condition in if statement
```

**Watch out:** The braces are always necessary, also for one statement. The opening brace must be on the same line as `if`.

<DocLink href="https://go.dev/ref/spec#If_statements" />

## If with a short statement (`if x := f(); cond`) {#if-short-statement}

Runs a simple statement before the condition. Its variables exist only inside the `if`, `else if`, and `else` blocks.

| Form | Meaning |
|---|---|
| `if v := f(); v > 0 { ... }` | Declares `v`, then tests it |
| `if err := f(); err != nil { ... }` | The usual error check for a call with one result |
| `if v, ok := m[k]; ok { ... }` | Comma-ok test of a map read |
| `if x = g(); x > 0 { ... }` | Assigns to an existing variable. Any simple statement is allowed. |

```go body imports=fmt,strconv
if n, err := strconv.Atoi("42"); err != nil {
	fmt.Println("error:", err)
} else {
	fmt.Println("number:", n) // n and err are visible in else
}
// n and err are not visible here
// Output:
// number: 42
```

**Watch out:** A `:=` in the short statement can shadow a variable of the same name outside the `if`.

<DocLink href="https://go.dev/ref/spec#If_statements" />

## Else and else if (`else`, `else if`) {#else}

Gives a block for the false case, or a chain of more conditions.

| Form | Meaning |
|---|---|
| `if c { ... } else { ... }` | The second block runs when `c` is false |
| `if a { ... } else if b { ... }` | Tests `b` only when `a` is false |
| `} else if v := f(); v > 0 {` | Each `else if` can have its own short statement |

```go body imports=fmt
for _, n := range []int{-3, 0, 8} {
	if n < 0 {
		fmt.Println(n, "negative")
	} else if n == 0 {
		fmt.Println(n, "zero")
	} else {
		fmt.Println(n, "positive")
	}
}
// Output:
// -3 negative
// 0 zero
// 8 positive
```

```go norun
// norun: does not compile
x := 1
if x > 0 {
	x--
}
else { // a semicolon was inserted after the closing brace
	x++
}
// error: syntax error: unexpected keyword else
```

**Watch out:** Put `else` on the same line as the closing brace `}`. Go inserts a semicolon at the end of the line with `}`.

<DocLink href="https://go.dev/ref/spec#If_statements" />

## Expression switch (`switch`) {#expression-switch}

Compares one value with the case expressions, from top to bottom, and runs the first case that matches.

| Form | Meaning |
|---|---|
| `switch x { case v: ... }` | Runs the case where `x == v` |
| `case f(), y + 1:` | Case expressions do not need to be constants |
| `switch f() { ... }` | The switch expression is evaluated once |
| `break` in a case | Ends the `switch` statement early |

```go body imports=fmt
day := 3
switch day {
case 1:
	fmt.Println("Monday")
case 2:
	fmt.Println("Tuesday")
case 3:
	fmt.Println("Wednesday")
default:
	fmt.Println("other day")
}
// Output:
// Wednesday
```

**Watch out:** Only one case runs. Control does not go on to the next case unless you use `fallthrough`.
A `break` inside a case ends the `switch`, not a surrounding `for` loop. Use a label to end the loop.

<DocLink href="https://go.dev/ref/spec#Expression_switches" />

## Switch with a short statement (`switch x := f(); x`) {#switch-short-statement}

Runs a simple statement before the switch expression. Its variables exist only inside the `switch`.

| Form | Meaning |
|---|---|
| `switch x := f(); x { ... }` | Declares `x`, then switches on it |
| `switch x := f(); { ... }` | Short statement and no switch expression: cases are conditions |
| `switch err := f(); { case err != nil: ... }` | Tests a result in boolean cases |

```go body imports=fmt,strings
switch s := strings.ToLower("GO"); s {
case "go":
	fmt.Println("matched", s)
default:
	fmt.Println("no match")
}
// Output:
// matched go
```

<DocLink href="https://go.dev/ref/spec#Switch_statements" />

## Switch with no condition (`switch {`) {#switch-no-condition}

A switch with no expression runs the first case whose condition is true. It replaces a long `if`-`else` chain.

| Form | Meaning |
|---|---|
| `switch { case cond: ... }` | The same as `switch true { ... }` |
| `case a > 0 && b > 0:` | Each case expression must be a boolean |

```go body imports=fmt
score := 82
switch {
case score >= 90:
	fmt.Println("A")
case score >= 80:
	fmt.Println("B")
default:
	fmt.Println("C")
}
// Output:
// B
```

**Watch out:** The cases are tested in order. Put the most specific condition first.

<DocLink href="https://go.dev/ref/spec#Expression_switches" />

## Many values in one case (`case a, b, c:`) {#case-list}

A case can list many expressions. The case matches when any one of them is equal to the switch value.

| Form | Meaning |
|---|---|
| `case 'a', 'e', 'i':` | Matches any of the three values |
| `case x, y:` | Expressions are tested from left to right. The test stops at the first match. |

```go body imports=fmt
for _, c := range "a1 " {
	switch c {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Println("vowel")
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		fmt.Println("digit")
	case ' ', '\t':
		fmt.Println("space")
	}
}
// Output:
// vowel
// digit
// space
```

```go norun
// norun: does not compile
x := 2
switch x {
case 1, 2:
case 2: // the same constant again
}
// error: duplicate case 2
```

**Watch out:** Two equal constants in the cases of one switch do not compile. This is an implementation restriction that the specification allows.

<DocLink href="https://go.dev/ref/spec#Expression_switches" />

## Fallthrough statement (`fallthrough`) {#fallthrough}

Moves control to the first statement of the next case. The next case expression is not tested.

| Form | Meaning |
|---|---|
| `fallthrough` | Must be the last statement of a case in an expression switch |
| `fallthrough` in the last case | Not allowed: there is no next case |
| `fallthrough` in a type switch | Not allowed |

```go body imports=fmt
n := 1
switch n {
case 1:
	fmt.Println("one")
	fallthrough
case 2:
	fmt.Println("two, reached by fallthrough")
case 3:
	fmt.Println("three")
}
// Output:
// one
// two, reached by fallthrough
```

```go norun
// norun: does not compile
switch n := 1; n {
case 1:
	fallthrough // no case follows
}
// error: cannot fallthrough final case in switch
```

**Watch out:** `fallthrough` cannot be inside an `if` in the case. It must be the last statement of the case itself.

<DocLink href="https://go.dev/ref/spec#Fallthrough_statements" />

## Default case (`default`) {#default}

Runs when no other case matches. A switch has at most one `default`.

| Form | Meaning |
|---|---|
| `default:` | Runs when no case matches |
| `default` first or in the middle | Allowed. It still runs only when no case matches. |
| No `default` | When no case matches, the switch does nothing |

```go body imports=fmt
for _, x := range []int{5, 500} {
	switch {
	default:
		fmt.Println(x, "is small")
	case x > 100:
		fmt.Println(x, "is large")
	}
}
// Output:
// 5 is small
// 500 is large
```

**Watch out:** In a `select` statement, `default` makes the select not wait. See [Goroutines and channels](./goroutines-and-channels#select-default).

<DocLink href="https://go.dev/ref/spec#Switch_statements" />
